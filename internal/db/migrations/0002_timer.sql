-- At most one running timer. Stopping it turns it into entries; the timer
-- lives in the database so it survives a restart or a crash.
CREATE TABLE timer (
  id            INTEGER PRIMARY KEY CHECK (id = 1),
  project_id    INTEGER NOT NULL REFERENCES projects(id),
  started_at    TEXT NOT NULL,  -- local ISO time with seconds, e.g. 2026-12-01T09:00:12
  note          TEXT,
  kept_through  TEXT            -- date of the last midnight the user chose to keep running through
);
