-- 0008 -- supplements as a first-class entity, with weekday schedules,
-- optional routine linkage, and an intake log (taken/skipped).

CREATE TABLE supplements (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id  INTEGER NOT NULL REFERENCES users(id),
    name     TEXT    NOT NULL,
    dosage   REAL    NOT NULL DEFAULT 1,
    unit     TEXT    NOT NULL DEFAULT '',
    instructions TEXT NOT NULL DEFAULT '',
    -- Same ISO weekday bitmask as routines (bit 0 = Monday ... bit 6 =
    -- Sunday); ignored when routine_id is set.
    days_of_week INTEGER NOT NULL DEFAULT 0,
    timing       INTEGER NOT NULL DEFAULT 0, -- mirrors SupplementTiming
    custom_timing_label TEXT NOT NULL DEFAULT '',
    routine_id INTEGER REFERENCES routines(id),
    created_at INTEGER NOT NULL,
    archived_at INTEGER
);

CREATE TABLE supplement_intakes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id       INTEGER NOT NULL REFERENCES users(id),
    supplement_id INTEGER NOT NULL REFERENCES supplements(id),
    status        INTEGER NOT NULL, -- mirrors IntakeStatus
    dosage        REAL    NOT NULL,
    taken_at      INTEGER NOT NULL,
    client_id     TEXT    NOT NULL,
    UNIQUE(user_id, client_id)
);

CREATE INDEX idx_supplement_intakes_supp ON supplement_intakes(supplement_id, taken_at);
