CREATE TABLE projects (
  id          INTEGER PRIMARY KEY,
  name        TEXT NOT NULL UNIQUE COLLATE NOCASE,
  color       TEXT NOT NULL DEFAULT '#4f7cff',
  archived    INTEGER NOT NULL DEFAULT 0,
  created_at  TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE entries (
  id          INTEGER PRIMARY KEY,
  project_id  INTEGER NOT NULL REFERENCES projects(id),
  start_at    TEXT NOT NULL,   -- local ISO time, e.g. 2026-12-01T09:00
  end_at      TEXT NOT NULL,
  note        TEXT,
  created_at  TEXT NOT NULL DEFAULT (datetime('now')),
  CHECK (end_at > start_at),
  CHECK (substr(start_at, 1, 10) = substr(end_at, 1, 10))  -- same day
);
CREATE INDEX idx_entries_start ON entries(start_at);

CREATE TABLE reminders (
  id            INTEGER PRIMARY KEY,
  kind          TEXT NOT NULL CHECK (kind IN ('scheduled', 'idle')),
  time          TEXT,            -- 'HH:MM' for scheduled
  weekdays      TEXT,            -- e.g. '1,2,3,4,5' (Mon=1)
  idle_minutes  INTEGER,         -- for idle
  enabled       INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE settings (
  key    TEXT PRIMARY KEY,
  value  TEXT NOT NULL
);  -- work_start, work_end, work_days, launch_at_login
