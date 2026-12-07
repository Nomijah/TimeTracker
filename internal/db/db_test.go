package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func open(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sub", "test.db")
	conn, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn, path
}

func TestOpenCreatesSchema(t *testing.T) {
	conn, _ := open(t)
	for _, table := range []string{"projects", "entries", "reminders", "settings", "timer", "timer_segment"} {
		var n int
		if err := conn.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
			t.Errorf("table %s: %v", table, err)
		}
	}
	var v int
	if err := conn.QueryRow("PRAGMA user_version").Scan(&v); err != nil || v != 3 {
		t.Errorf("user_version = %d, %v; want 3", v, err)
	}
}

func TestReopenIsIdempotentAndSkipsBackup(t *testing.T) {
	conn, path := open(t)
	if _, err := conn.Exec("INSERT INTO projects (name) VALUES ('keep me')"); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	again, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = again.Close() }()
	var n int
	if err := again.QueryRow("SELECT COUNT(*) FROM projects").Scan(&n); err != nil || n != 1 {
		t.Errorf("projects = %d, %v; want 1", n, err)
	}
	if matches, _ := filepath.Glob(path + ".bak-*"); len(matches) != 0 {
		t.Errorf("unexpected backups when schema was current: %v", matches)
	}
}

func rawOpen(t *testing.T, path string) *sql.DB {
	t.Helper()
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	conn.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func version(t *testing.T, conn *sql.DB) int {
	t.Helper()
	var v int
	if err := conn.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestPendingMigrationBacksUpFirst(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.db")
	conn := rawOpen(t, path)
	m1 := migration{1, "0001_a.sql", "CREATE TABLE a (x)"}
	m2 := migration{2, "0002_b.sql", "CREATE TABLE b (y)"}

	if err := migrate(conn, path, []migration{m1}); err != nil {
		t.Fatal(err)
	}
	if matches, _ := filepath.Glob(path + ".bak-*"); len(matches) != 0 {
		t.Errorf("fresh database was backed up: %v", matches)
	}
	if _, err := conn.Exec("INSERT INTO a VALUES (1)"); err != nil {
		t.Fatal(err)
	}

	if err := migrate(conn, path, []migration{m1, m2}); err != nil {
		t.Fatal(err)
	}
	if v := version(t, conn); v != 2 {
		t.Errorf("version = %d; want 2", v)
	}
	matches, _ := filepath.Glob(path + ".bak-1-*")
	if len(matches) != 1 {
		t.Fatalf("want one backup of version 1, got %v", matches)
	}
	// The backup holds the pre-migration state: table a, no table b.
	bak := rawOpen(t, matches[0])
	if err := bak.QueryRow("SELECT COUNT(*) FROM a").Scan(new(int)); err != nil {
		t.Errorf("backup missing table a: %v", err)
	}
	if err := bak.QueryRow("SELECT COUNT(*) FROM b").Scan(new(int)); err == nil {
		t.Error("backup unexpectedly contains table b")
	}
}

func TestFailedMigrationRollsBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.db")
	conn := rawOpen(t, path)
	m1 := migration{1, "0001_a.sql", "CREATE TABLE a (x)"}
	bad := migration{2, "0002_bad.sql", "CREATE TABLE c (z); INSERT INTO nope VALUES (1)"}
	if err := migrate(conn, path, []migration{m1}); err != nil {
		t.Fatal(err)
	}
	if err := migrate(conn, path, []migration{m1, bad}); err == nil {
		t.Fatal("bad migration succeeded")
	}
	if v := version(t, conn); v != 1 {
		t.Errorf("version = %d after failed migration; want 1", v)
	}
	if err := conn.QueryRow("SELECT COUNT(*) FROM c").Scan(new(int)); err == nil {
		t.Error("partial migration was not rolled back")
	}
}

func TestNewerSchemaIsRefused(t *testing.T) {
	conn, path := open(t)
	if _, err := conn.Exec("PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	if _, err := Open(path); err == nil || !strings.Contains(err.Error(), "newer") {
		t.Errorf("err = %v; want 'newer' refusal", err)
	}
}

func TestLoadMigrationsContiguous(t *testing.T) {
	migs, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	if len(migs) == 0 {
		t.Fatal("no migrations embedded")
	}
}

func TestBackupCopiesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	if err := os.WriteFile(path, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := backup(path, 3); err != nil {
		t.Fatal(err)
	}
	matches, _ := filepath.Glob(path + ".bak-3-*")
	if len(matches) != 1 {
		t.Fatalf("backups = %v", matches)
	}
	if b, _ := os.ReadFile(matches[0]); string(b) != "data" {
		t.Errorf("backup content = %q", b)
	}
}

func TestSchemaAllowsOnlyOneTimer(t *testing.T) {
	conn, _ := open(t)
	if _, err := conn.Exec("INSERT INTO projects (id, name) VALUES (1, 'a'), (2, 'b')"); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec("INSERT INTO timer (id, project_id, started_at) VALUES (1, 1, '2026-12-01T09:00:00')"); err != nil {
		t.Fatalf("first timer rejected: %v", err)
	}
	if _, err := conn.Exec("INSERT INTO timer (id, project_id, started_at) VALUES (1, 2, '2026-12-01T10:00:00')"); err == nil {
		t.Error("a second timer with the same id was accepted")
	}
	if _, err := conn.Exec("INSERT INTO timer (id, project_id, started_at) VALUES (2, 2, '2026-12-01T10:00:00')"); err == nil {
		t.Error("a timer with an id other than 1 was accepted, so more than one could run")
	}
	if _, err := conn.Exec("DELETE FROM projects WHERE id = 1"); err == nil {
		t.Error("deleted a project that a timer is running on")
	}
}

func TestUpgradeFromVersion1KeepsDataAndBacksUp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	migs, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	raw := rawOpen(t, path)
	if err := migrate(raw, path, migs[:1]); err != nil { // an install that only has the first migration
		t.Fatal(err)
	}
	if _, err := raw.Exec("INSERT INTO projects (id, name) VALUES (1, 'kept')"); err != nil {
		t.Fatal(err)
	}
	_ = raw.Close()

	conn, err := Open(path) // the new version opens it
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	var n int
	if err := conn.QueryRow("SELECT COUNT(*) FROM projects WHERE name = 'kept'").Scan(&n); err != nil || n != 1 {
		t.Errorf("existing data lost: %d, %v", n, err)
	}
	if err := conn.QueryRow("SELECT COUNT(*) FROM timer").Scan(&n); err != nil {
		t.Errorf("timer table missing after upgrade: %v", err)
	}
	if matches, _ := filepath.Glob(path + ".bak-1-*"); len(matches) != 1 {
		t.Errorf("want one backup of the version-1 database, got %v", matches)
	}
}

func TestUpgradeFromVersion2KeepsARunningTimerRunning(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v2.db")
	migs, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	raw := rawOpen(t, path)
	if err := migrate(raw, path, migs[:2]); err != nil { // an install from before pausing existed
		t.Fatal(err)
	}
	for _, q := range []string{
		"INSERT INTO projects (id, name) VALUES (1, 'Work')",
		"INSERT INTO timer (id, project_id, started_at) VALUES (1, 1, '2026-12-01T09:00:12')",
	} {
		if _, err := raw.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	_ = raw.Close()

	conn, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	var started, running string
	if err := conn.QueryRow("SELECT started_at, run_started_at FROM timer").Scan(&started, &running); err != nil {
		t.Fatal(err)
	}
	if running != started {
		t.Errorf("run_started_at = %q; a timer that was running must stay running, from %q", running, started)
	}
	if matches, _ := filepath.Glob(path + ".bak-2-*"); len(matches) != 1 {
		t.Errorf("want one backup of the version-2 database, got %v", matches)
	}
}

func TestSegmentsMustEndAfterTheyStart(t *testing.T) {
	conn, _ := open(t)
	if _, err := conn.Exec("INSERT INTO timer_segment (start_at, end_at) VALUES ('2026-12-01T09:00:00', '2026-12-01T10:00:00')"); err != nil {
		t.Errorf("valid segment rejected: %v", err)
	}
	if _, err := conn.Exec("INSERT INTO timer_segment (start_at, end_at) VALUES ('2026-12-01T10:00:00', '2026-12-01T10:00:00')"); err == nil {
		t.Error("an empty segment was accepted")
	}
	if _, err := conn.Exec("INSERT INTO timer_segment (start_at, end_at) VALUES ('2026-12-01T11:00:00', '2026-12-01T10:00:00')"); err == nil {
		t.Error("a segment ending before it starts was accepted")
	}
}

func TestSchemaEnforcesSlotRules(t *testing.T) {
	conn, _ := open(t)
	if _, err := conn.Exec("INSERT INTO projects (id, name) VALUES (1, 'p')"); err != nil {
		t.Fatal(err)
	}
	insert := func(start, end string) error {
		_, err := conn.Exec("INSERT INTO entries (project_id, start_at, end_at) VALUES (1, ?, ?)", start, end)
		return err
	}
	if err := insert("2026-12-01T09:00", "2026-12-01T10:00"); err != nil {
		t.Errorf("valid slot rejected: %v", err)
	}
	if err := insert("2026-12-01T10:00", "2026-12-01T10:00"); err == nil {
		t.Error("zero-length slot accepted")
	}
	if err := insert("2026-12-01T11:00", "2026-12-01T10:00"); err == nil {
		t.Error("end before start accepted")
	}
	if err := insert("2026-12-01T23:00", "2026-12-02T01:00"); err == nil {
		t.Error("slot crossing midnight accepted")
	}
	if _, err := conn.Exec("INSERT INTO entries (project_id, start_at, end_at) VALUES (99, '2026-12-01T09:00', '2026-12-01T10:00')"); err == nil {
		t.Error("entry with unknown project accepted (foreign keys off?)")
	}
}
