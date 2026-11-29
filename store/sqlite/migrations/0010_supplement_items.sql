-- 0010 -- routine items can be supplements (ordered steps in the routine),
-- replacing the routine_supplements link table: association is now POSITION
-- in the routine, not a side link.

-- Rebuild routine_items: exercise_id loses NOT NULL (items are exercise XOR
-- supplement), supplement_id is added.
CREATE TABLE routine_items_new (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    routine_id    INTEGER NOT NULL REFERENCES routines(id) ON DELETE CASCADE,
    exercise_id   INTEGER REFERENCES exercises(id) ON DELETE CASCADE,
    supplement_id INTEGER REFERENCES supplements(id) ON DELETE CASCADE,
    position      INTEGER NOT NULL,
    UNIQUE(routine_id, position)
);

INSERT INTO routine_items_new(id, routine_id, exercise_id, position)
    SELECT id, routine_id, exercise_id, position FROM routine_items;

-- Existing routine links become ordered items, appended at the end of each
-- routine (the subquery re-evaluates per row, so multiple supplements stack).
INSERT INTO routine_items_new(routine_id, supplement_id, position)
    SELECT rs.routine_id, rs.supplement_id,
           (SELECT COALESCE(MAX(position), -1) + 1 FROM routine_items_new ri
            WHERE ri.routine_id = rs.routine_id)
    FROM routine_supplements rs
    ORDER BY rs.routine_id, rs.supplement_id;

DROP TABLE routine_items;
ALTER TABLE routine_items_new RENAME TO routine_items;

DROP TABLE routine_supplements;
