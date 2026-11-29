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
-- routine. Positions are computed from the SOURCE tables with a window
-- function (one row per link): a correlated subquery against the target
-- table inside INSERT..SELECT is evaluated once, not per row, which
-- collides on UNIQUE(routine_id, position) for routines with 2+ links.
INSERT INTO routine_items_new(routine_id, supplement_id, position)
    SELECT rs.routine_id, rs.supplement_id,
           COALESCE(b.base, 0)
             + ROW_NUMBER() OVER (PARTITION BY rs.routine_id
                                  ORDER BY rs.supplement_id) - 1
    FROM routine_supplements rs
    LEFT JOIN (SELECT routine_id, MAX(position) + 1 AS base
               FROM routine_items GROUP BY routine_id) b
      ON b.routine_id = rs.routine_id
    ORDER BY rs.routine_id, rs.supplement_id;

DROP TABLE routine_items;
ALTER TABLE routine_items_new RENAME TO routine_items;

DROP TABLE routine_supplements;
