package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/geekgonecrazy/training-log/store"
)

type routineStore struct{ db *sql.DB }

func (s *routineStore) List(ctx context.Context, userID int64, includeArchived bool) ([]*store.Routine, error) {
	defer trackDBOp("select", "routines", "List")()
	q := `SELECT id, user_id, name, created_at, archived_at, alternate_sets, days_of_week FROM routines WHERE user_id = ?`
	if !includeArchived {
		q += ` AND archived_at IS NULL`
	}
	q += ` ORDER BY name COLLATE NOCASE ASC`
	rows, err := s.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*store.Routine
	for rows.Next() {
		r, err := scanRoutine(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, r := range out {
		items, err := s.loadItems(ctx, r.ID)
		if err != nil {
			return nil, err
		}
		r.Items = items
	}
	return out, nil
}

func (s *routineStore) Get(ctx context.Context, userID, id int64) (*store.Routine, error) {
	defer trackDBOp("select", "routines", "Get")()
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, user_id, name, created_at, archived_at, alternate_sets, days_of_week FROM routines WHERE user_id = ? AND id = ?`,
		userID, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, store.ErrNotFound
	}
	r, err := scanRoutine(rows)
	if err != nil {
		return nil, err
	}
	items, err := s.loadItems(ctx, r.ID)
	if err != nil {
		return nil, err
	}
	r.Items = items
	return r, nil
}

func (s *routineStore) Create(ctx context.Context, userID int64, name string, items []store.RoutineItemInput, alternateSets bool, days []time.Weekday) (*store.Routine, error) {
	defer trackDBOp("insert", "routines", "Create")()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck

	now := time.Now().Unix()
	res, err := tx.ExecContext(ctx,
		`INSERT INTO routines(user_id, name, created_at, alternate_sets, days_of_week) VALUES(?, ?, ?, ?, ?)`,
		userID, name, now, boolToInt(alternateSets), daysToBitmask(days))
	if err != nil {
		return nil, fmt.Errorf("insert routine: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	if err := replaceItemsTx(ctx, tx, userID, id, items); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, userID, id)
}

func (s *routineStore) Update(ctx context.Context, userID, id int64, name string, items []store.RoutineItemInput, alternateSets bool, days []time.Weekday) (*store.Routine, error) {
	defer trackDBOp("update", "routines", "Update")()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck

	res, err := tx.ExecContext(ctx,
		`UPDATE routines SET name = ?, alternate_sets = ?, days_of_week = ? WHERE user_id = ? AND id = ?`,
		name, boolToInt(alternateSets), daysToBitmask(days), userID, id)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, store.ErrNotFound
	}
	if items != nil {
		if err := replaceItemsTx(ctx, tx, userID, id, items); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, userID, id)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// daysToBitmask packs weekdays into the days_of_week column: bit 0 = Monday
// ... bit 6 = Sunday (ISO order, see migration 0006).
func daysToBitmask(days []time.Weekday) int64 {
	var m int64
	for _, d := range days {
		m |= 1 << ((int(d) + 6) % 7) // time.Weekday: Sunday=0 → Monday lands on bit 0
	}
	return m
}

// bitmaskToDays is the inverse of daysToBitmask, returned in Mon..Sun order.
func bitmaskToDays(mask int64) []time.Weekday {
	var out []time.Weekday
	for bit := 0; bit < 7; bit++ {
		if mask&(1<<bit) != 0 {
			out = append(out, time.Weekday((bit+1)%7)) // bit 0 (Monday) → time.Monday=1
		}
	}
	return out
}

func (s *routineStore) Archive(ctx context.Context, userID, id int64, at time.Time) error {
	defer trackDBOp("update", "routines", "Archive")()
	res, err := s.db.ExecContext(ctx,
		`UPDATE routines SET archived_at = ? WHERE user_id = ? AND id = ? AND archived_at IS NULL`,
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

func (s *routineStore) ListActiveRuns(ctx context.Context, userID int64) ([]*store.ActiveRun, error) {
	defer trackDBOp("select", "routine_runs", "ListActiveRuns")()
	rows, err := s.db.QueryContext(ctx, `
		SELECT r.id, r.user_id, r.routine_id, ro.name, r.started_at, r.checkpoint_json, r.checkpointed_at, r.overall_rpe
		FROM routine_runs r
		JOIN routines ro ON ro.id = r.routine_id
		WHERE r.user_id = ? AND r.ended_at IS NULL
		ORDER BY r.started_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*store.ActiveRun
	for rows.Next() {
		var (
			run     store.RoutineRun
			name    string
			started int64
			cpJSON  sql.NullString
			cpAt    sql.NullInt64
			overall sql.NullInt64
		)
		if err := rows.Scan(&run.ID, &run.UserID, &run.RoutineID, &name, &started, &cpJSON, &cpAt, &overall); err != nil {
			return nil, err
		}
		run.StartedAt = time.Unix(started, 0).UTC()
		if overall.Valid {
			v := int32(overall.Int64)
			run.OverallRPE = &v
		}
		if cpAt.Valid {
			ts := time.Unix(cpAt.Int64, 0).UTC()
			run.CheckpointedAt = &ts
		}
		if cpJSON.Valid && cpJSON.String != "" {
			var cp store.RunCheckpoint
			if err := json.Unmarshal([]byte(cpJSON.String), &cp); err == nil {
				run.Checkpoint = &cp
			}
		}
		out = append(out, &store.ActiveRun{Run: &run, RoutineName: name})
	}
	return out, rows.Err()
}

func (s *routineStore) StartRun(ctx context.Context, userID, routineID int64, startedAt time.Time) (*store.RoutineRun, error) {
	defer trackDBOp("insert", "routine_runs", "StartRun")()
	// Verify ownership of the routine.
	var ownedID int64
	err := s.db.QueryRowContext(ctx,
		`SELECT id FROM routines WHERE id = ? AND user_id = ?`, routineID, userID).Scan(&ownedID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	res, err := s.db.ExecContext(ctx,
		`INSERT INTO routine_runs(user_id, routine_id, started_at) VALUES(?, ?, ?)`,
		userID, routineID, startedAt.Unix())
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &store.RoutineRun{
		ID:        id,
		UserID:    userID,
		RoutineID: routineID,
		StartedAt: startedAt.UTC(),
	}, nil
}

func (s *routineStore) EndRun(ctx context.Context, userID, runID int64, endedAt time.Time, overallRPE *int32) (*store.RoutineRun, error) {
	defer trackDBOp("update", "routine_runs", "EndRun")()
	// Clear the checkpoint: the run is over, so the resume state is dead weight.
	res, err := s.db.ExecContext(ctx,
		`UPDATE routine_runs SET ended_at = ?, overall_rpe = ?, checkpoint_json = NULL, checkpointed_at = NULL
		 WHERE id = ? AND user_id = ? AND ended_at IS NULL`,
		endedAt.Unix(), nullableInt32(overallRPE), runID, userID)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		// Either not found or already ended; treat as not-found for simplicity.
		return nil, store.ErrNotFound
	}
	return s.GetRun(ctx, userID, runID)
}

func (s *routineStore) CheckpointRun(ctx context.Context, userID, runID int64, cp *store.RunCheckpoint, at time.Time) (*store.RoutineRun, error) {
	defer trackDBOp("update", "routine_runs", "CheckpointRun")()
	blob, err := json.Marshal(cp)
	if err != nil {
		return nil, fmt.Errorf("marshal checkpoint: %w", err)
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE routine_runs SET checkpoint_json = ?, checkpointed_at = ? WHERE id = ? AND user_id = ? AND ended_at IS NULL`,
		string(blob), at.Unix(), runID, userID)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		// Missing run, or already ended — checkpoints are moot either way.
		return nil, store.ErrNotFound
	}
	return s.GetRun(ctx, userID, runID)
}

func (s *routineStore) GetRun(ctx context.Context, userID, runID int64) (*store.RoutineRun, error) {
	defer trackDBOp("select", "routine_runs", "GetRun")()
	row := s.db.QueryRowContext(ctx,
		`SELECT id, user_id, routine_id, started_at, ended_at, checkpoint_json, checkpointed_at, overall_rpe FROM routine_runs WHERE id = ? AND user_id = ?`,
		runID, userID)
	var (
		r       store.RoutineRun
		started int64
		ended   sql.NullInt64
		ckpt    sql.NullString
		ckptAt  sql.NullInt64
		overall sql.NullInt64
	)
	if err := row.Scan(&r.ID, &r.UserID, &r.RoutineID, &started, &ended, &ckpt, &ckptAt, &overall); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	r.StartedAt = time.Unix(started, 0).UTC()
	if ended.Valid {
		ts := time.Unix(ended.Int64, 0).UTC()
		r.EndedAt = &ts
	}
	if overall.Valid {
		v := int32(overall.Int64)
		r.OverallRPE = &v
	}
	if ckptAt.Valid {
		ts := time.Unix(ckptAt.Int64, 0).UTC()
		r.CheckpointedAt = &ts
	}
	if ckpt.Valid {
		// A corrupt checkpoint is treated as no checkpoint: resuming fresh
		// beats failing to load the run at all.
		var cp store.RunCheckpoint
		if err := json.Unmarshal([]byte(ckpt.String), &cp); err == nil {
			r.Checkpoint = &cp
		}
	}
	return &r, nil
}

func (s *routineStore) loadItems(ctx context.Context, routineID int64) ([]*store.RoutineItem, error) {
	defer trackDBOp("select", "routine_items", "loadItems")()
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, routine_id, exercise_id, supplement_id, position FROM routine_items WHERE routine_id = ? ORDER BY position`,
		routineID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*store.RoutineItem
	for rows.Next() {
		var i store.RoutineItem
		var exerciseID, supplementID sql.NullInt64
		if err := rows.Scan(&i.ID, &i.RoutineID, &exerciseID, &supplementID, &i.Position); err != nil {
			return nil, err
		}
		if exerciseID.Valid {
			i.ExerciseID = exerciseID.Int64
		}
		if supplementID.Valid {
			i.SupplementID = supplementID.Int64
		}
		out = append(out, &i)
	}
	return out, rows.Err()
}

func replaceItemsTx(ctx context.Context, tx *sql.Tx, userID, routineID int64, items []store.RoutineItemInput) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM routine_items WHERE routine_id = ?`, routineID); err != nil {
		return fmt.Errorf("clear routine_items: %w", err)
	}
	for pos, item := range items {
		var insertErr error
		switch {
		case item.ExerciseID != 0 && item.SupplementID != 0:
			return fmt.Errorf("item %d: exercise and supplement are mutually exclusive", pos)
		case item.ExerciseID != 0:
			// Verify the exercise belongs to the user.
			var ok int64
			err := tx.QueryRowContext(ctx,
				`SELECT id FROM exercises WHERE id = ? AND user_id = ?`, item.ExerciseID, userID).Scan(&ok)
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("exercise %d: %w", item.ExerciseID, store.ErrNotFound)
			}
			if err != nil {
				return err
			}
			_, insertErr = tx.ExecContext(ctx,
				`INSERT INTO routine_items(routine_id, exercise_id, position) VALUES(?, ?, ?)`,
				routineID, item.ExerciseID, pos)
		case item.SupplementID != 0:
			// Verify the supplement belongs to the user.
			var ok int64
			err := tx.QueryRowContext(ctx,
				`SELECT id FROM supplements WHERE id = ? AND user_id = ?`, item.SupplementID, userID).Scan(&ok)
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("supplement %d: %w", item.SupplementID, store.ErrNotFound)
			}
			if err != nil {
				return err
			}
			_, insertErr = tx.ExecContext(ctx,
				`INSERT INTO routine_items(routine_id, supplement_id, position) VALUES(?, ?, ?)`,
				routineID, item.SupplementID, pos)
		default:
			return fmt.Errorf("item %d: must reference an exercise or a supplement", pos)
		}
		if insertErr != nil {
			return fmt.Errorf("insert routine_item: %w", insertErr)
		}
	}
	return nil
}

func scanRoutine(rows *sql.Rows) (*store.Routine, error) {
	var (
		r         store.Routine
		created   int64
		archived  sql.NullInt64
		alternate int64
		days      int64
	)
	if err := rows.Scan(&r.ID, &r.UserID, &r.Name, &created, &archived, &alternate, &days); err != nil {
		return nil, err
	}
	r.CreatedAt = time.Unix(created, 0).UTC()
	r.AlternateSets = alternate != 0
	r.DaysOfWeek = bitmaskToDays(days)
	if archived.Valid {
		ts := time.Unix(archived.Int64, 0).UTC()
		r.ArchivedAt = &ts
	}
	return &r, nil
}
