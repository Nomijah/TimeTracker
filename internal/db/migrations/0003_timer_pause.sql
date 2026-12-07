-- Pausing a timer. A timer is a series of stretches: the finished ones are kept
-- in timer_segment until the timer stops (then each becomes an entry), and
-- run_started_at is when the stretch being timed now began.
ALTER TABLE timer ADD COLUMN run_started_at TEXT;  -- NULL while the timer is paused

-- A timer that was already running is on its first stretch, which began when it started.
UPDATE timer SET run_started_at = started_at;

CREATE TABLE timer_segment (
  id        INTEGER PRIMARY KEY,
  start_at  TEXT NOT NULL,  -- local ISO time with seconds
  end_at    TEXT NOT NULL,
  CHECK (end_at > start_at)
);
