-- 0004 -- runner checkpoints: last-known runner state per routine run,
-- written by the client as the run progresses. If the OS kills the PWA
-- mid-set (iOS does this freely when backgrounded), the runner reads this
-- back on load and resumes where it left off — including the in-flight
-- set's start time, so elapsed time is computed against the wall clock.
ALTER TABLE routine_runs ADD COLUMN checkpoint_json TEXT;
ALTER TABLE routine_runs ADD COLUMN checkpointed_at INTEGER;
