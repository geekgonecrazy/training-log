package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/geekgonecrazy/training-log/store"
)

type supplementStore struct{ db *sql.DB }

const supplementCols = `id, user_id, name, dosage, unit, instructions, days_of_week,
	timing, custom_timing_label, created_at, archived_at`

func (s *supplementStore) List(ctx context.Context, userID int64, includeArchived bool) ([]*store.Supplement, error) {
	defer trackDBOp("select", "supplements", "List")()
	q := `SELECT ` + supplementCols + ` FROM supplements WHERE user_id = ?`
	if !includeArchived {
		q += ` AND archived_at IS NULL`
	}
	q += ` ORDER BY name COLLATE NOCASE ASC`
	rows, err := s.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*store.Supplement
	for rows.Next() {
		sup, err := scanSupplement(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sup)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.attachRoutines(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *supplementStore) Get(ctx context.Context, userID, id int64) (*store.Supplement, error) {
	defer trackDBOp("select", "supplements", "Get")()
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+supplementCols+` FROM supplements WHERE user_id = ? AND id = ?`,
		userID, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, store.ErrNotFound
	}
	sup, err := scanSupplement(rows)
	if err != nil {
		return nil, err
	}
	if err := s.attachRoutines(ctx, []*store.Supplement{sup}); err != nil {
		return nil, err
	}
	return sup, nil
}

// attachRoutines fills RoutineIDs for each supplement. Links are routine
// items with a supplement_id (schema 0010); a supplement listed multiple
// times in one routine still counts the routine once.
func (s *supplementStore) attachRoutines(ctx context.Context, sups []*store.Supplement) error {
	if len(sups) == 0 {
		return nil
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT supplement_id, routine_id FROM routine_items
		WHERE supplement_id IS NOT NULL
		  AND routine_id IN (SELECT id FROM routines WHERE user_id = ?)
		ORDER BY routine_id`, sups[0].UserID)
	if err != nil {
		return err
	}
	defer rows.Close()

	byID := map[int64]*store.Supplement{}
	for _, sup := range sups {
		byID[sup.ID] = sup
	}
	for rows.Next() {
		var supID, routineID int64
		if err := rows.Scan(&supID, &routineID); err != nil {
			return err
		}
		if sup, ok := byID[supID]; ok {
			sup.RoutineIDs = append(sup.RoutineIDs, routineID)
		}
	}
	return rows.Err()
}

// setRoutinesTx replaces a supplement's routine links inside a transaction.
// Links are ordered routine items (schema 0010): each link is appended at
// the end of the routine's items.
func setRoutinesTx(ctx context.Context, tx *sql.Tx, supplementID int64, routineIDs []int64) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM routine_items WHERE supplement_id = ?`, supplementID); err != nil {
		return fmt.Errorf("clear routine links: %w", err)
	}
	for _, rid := range routineIDs {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO routine_items(routine_id, supplement_id, position)
			 VALUES(?, ?, (SELECT COALESCE(MAX(position), -1) + 1
			               FROM routine_items WHERE routine_id = ?))`,
			rid, supplementID, rid); err != nil {
			return fmt.Errorf("link routine: %w", err)
		}
	}
	return nil
}

func (s *supplementStore) Create(ctx context.Context, sup *store.Supplement) (int64, error) {
	defer trackDBOp("insert", "supplements", "Create")()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() //nolint:errcheck

	now := time.Now().Unix()
	res, err := tx.ExecContext(ctx, `
		INSERT INTO supplements(user_id, name, dosage, unit, instructions, days_of_week,
		                        timing, custom_timing_label, created_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		sup.UserID, sup.Name, sup.Dosage, sup.Unit, sup.Instructions,
		daysToBitmask(sup.DaysOfWeek), sup.Timing, sup.CustomTimingLabel, now)
	if err != nil {
		return 0, fmt.Errorf("insert supplement: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err := setRoutinesTx(ctx, tx, id, sup.RoutineIDs); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	sup.ID = id
	sup.CreatedAt = time.Unix(now, 0).UTC()
	return id, nil
}

func (s *supplementStore) Update(ctx context.Context, sup *store.Supplement) error {
	defer trackDBOp("update", "supplements", "Update")()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	res, err := tx.ExecContext(ctx, `
		UPDATE supplements
		SET name = ?, dosage = ?, unit = ?, instructions = ?, days_of_week = ?,
		    timing = ?, custom_timing_label = ?
		WHERE id = ? AND user_id = ? AND archived_at IS NULL`,
		sup.Name, sup.Dosage, sup.Unit, sup.Instructions,
		daysToBitmask(sup.DaysOfWeek), sup.Timing, sup.CustomTimingLabel,
		sup.ID, sup.UserID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return store.ErrNotFound
	}
	if err := setRoutinesTx(ctx, tx, sup.ID, sup.RoutineIDs); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *supplementStore) Archive(ctx context.Context, userID, id int64, at time.Time) error {
	defer trackDBOp("update", "supplements", "Archive")()
	res, err := s.db.ExecContext(ctx,
		`UPDATE supplements SET archived_at = ? WHERE user_id = ? AND id = ? AND archived_at IS NULL`,
		at.Unix(), userID, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (s *supplementStore) LogIntake(ctx context.Context, i *store.SupplementIntake) (*store.SupplementIntake, error) {
	defer trackDBOp("insert", "supplement_intakes", "LogIntake")()
	// Idempotent on (user_id, client_id).
	existing, err := s.getIntakeByClientID(ctx, i.UserID, i.ClientID)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}

	res, err := s.db.ExecContext(ctx, `
		INSERT INTO supplement_intakes(user_id, supplement_id, status, dosage, taken_at, client_id)
		VALUES(?, ?, ?, ?, ?, ?)`,
		i.UserID, i.SupplementID, i.Status, i.Dosage, i.TakenAt.Unix(), i.ClientID)
	if err != nil {
		// Concurrent insert may race; treat unique violation as idempotent return.
		if isUniqueViolation(err) {
			return s.getIntakeByClientID(ctx, i.UserID, i.ClientID)
		}
		return nil, fmt.Errorf("insert intake: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	i.ID = id
	return i, nil
}

func (s *supplementStore) ListIntakes(ctx context.Context, userID int64, supplementID *int64, from, to *time.Time, limit int32) ([]*store.SupplementIntake, error) {
	defer trackDBOp("select", "supplement_intakes", "ListIntakes")()
	var (
		clauses []string
		args    []any
	)
	clauses = append(clauses, "user_id = ?")
	args = append(args, userID)
	if supplementID != nil {
		clauses = append(clauses, "supplement_id = ?")
		args = append(args, *supplementID)
	}
	if from != nil {
		clauses = append(clauses, "taken_at >= ?")
		args = append(args, from.Unix())
	}
	if to != nil {
		clauses = append(clauses, "taken_at < ?")
		args = append(args, to.Unix())
	}
	q := `SELECT id, user_id, supplement_id, status, dosage, taken_at, client_id
		FROM supplement_intakes WHERE ` + strings.Join(clauses, " AND ") +
		` ORDER BY taken_at DESC`
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", limit)
	}
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*store.SupplementIntake
	for rows.Next() {
		i, err := scanIntake(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

func (s *supplementStore) getIntakeByClientID(ctx context.Context, userID int64, clientID string) (*store.SupplementIntake, error) {
	defer trackDBOp("select", "supplement_intakes", "getIntakeByClientID")()
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, user_id, supplement_id, status, dosage, taken_at, client_id
		 FROM supplement_intakes WHERE user_id = ? AND client_id = ?`,
		userID, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, store.ErrNotFound
	}
	return scanIntake(rows)
}

const intakeCols = `id, user_id, supplement_id, status, dosage, taken_at, client_id`

func scanIntake(rows *sql.Rows) (*store.SupplementIntake, error) {
	var (
		i     store.SupplementIntake
		taken int64
	)
	if err := rows.Scan(&i.ID, &i.UserID, &i.SupplementID, &i.Status, &i.Dosage, &taken, &i.ClientID); err != nil {
		return nil, err
	}
	i.TakenAt = time.Unix(taken, 0).UTC()
	return &i, nil
}

func scanSupplement(rows *sql.Rows) (*store.Supplement, error) {
	var (
		sup      store.Supplement
		created  int64
		archived sql.NullInt64
		days     int64
	)
	if err := rows.Scan(&sup.ID, &sup.UserID, &sup.Name, &sup.Dosage, &sup.Unit,
		&sup.Instructions, &days, &sup.Timing, &sup.CustomTimingLabel,
		&created, &archived); err != nil {
		return nil, err
	}
	sup.DaysOfWeek = bitmaskToDays(days)
	sup.CreatedAt = time.Unix(created, 0).UTC()
	if archived.Valid {
		ts := time.Unix(archived.Int64, 0).UTC()
		sup.ArchivedAt = &ts
	}
	return &sup, nil
}
