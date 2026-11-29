-- 0009 -- supplements can be linked to multiple routines (many-to-many).

CREATE TABLE routine_supplements (
    routine_id    INTEGER NOT NULL REFERENCES routines(id),
    supplement_id INTEGER NOT NULL REFERENCES supplements(id),
    PRIMARY KEY(routine_id, supplement_id)
);

-- Carry over the single-routine links from 0008.
INSERT INTO routine_supplements (routine_id, supplement_id)
    SELECT routine_id, id FROM supplements WHERE routine_id IS NOT NULL;

ALTER TABLE supplements DROP COLUMN routine_id;
