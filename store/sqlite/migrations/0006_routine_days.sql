-- 0006 -- routines can be scheduled on days of the week. Bitmask over ISO
-- weekdays: bit 0 = Monday ... bit 6 = Sunday. 0 = unscheduled (behaves as
-- before — no day affinity).
ALTER TABLE routines ADD COLUMN days_of_week INTEGER NOT NULL DEFAULT 0;
