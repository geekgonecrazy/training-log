-- 0007 -- run/walk exercises and perceived effort tracking.
--
-- Run sessions record what happened; walking time/distance, running
-- percentages and pace are derived at display time (total − running).
-- Effort: RPE 1-10 on every session (any kind), RIR (reps in reserve) for
-- counted/weighted, and one overall RPE per routine run.

-- RUN goals (distances stored in meters; UI shows miles).
ALTER TABLE exercises ADD COLUMN goal_distance_meters INTEGER;

-- Run session data.
ALTER TABLE sessions ADD COLUMN distance_meters INTEGER;      -- total distance covered
ALTER TABLE sessions ADD COLUMN run_distance_meters INTEGER;  -- of which spent running
ALTER TABLE sessions ADD COLUMN run_duration_seconds INTEGER; -- time spent running
ALTER TABLE sessions ADD COLUMN longest_run_seconds INTEGER;  -- longest continuous running interval
ALTER TABLE sessions ADD COLUMN avg_heart_rate INTEGER;
ALTER TABLE sessions ADD COLUMN max_heart_rate INTEGER;

-- Perceived effort.
ALTER TABLE sessions ADD COLUMN rpe INTEGER;                  -- 1 (very easy) .. 10 (max effort)
ALTER TABLE sessions ADD COLUMN rir INTEGER;                  -- reps in reserve (counted/weighted)
ALTER TABLE routine_runs ADD COLUMN overall_rpe INTEGER;      -- whole-routine effort
