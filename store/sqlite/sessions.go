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

type sessionStore struct{ db *sql.DB }

func (s *sessionStore) Log(ctx context.Context, sn *store.Session) (*store.Session, error) {
	defer trackDBOp("insert", "sessions", "Log")()
	// Idempotent on (user_id, client_id).
	existing, err := s.getByClientID(ctx, sn.UserID, sn.ClientID)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}

	res, err := s.db.ExecContext(ctx, `
		INSERT INTO sessions(user_id, exercise_id, routine_run_id, started_at, ended_at, status,
		                    count_completed, count_goal, duration_seconds, difficulty, notes, client_id,
		                    set_index, set_total, weight_lb,
		                    rpe, rir, distance_meters, run_distance_meters, run_duration_seconds,
		                    longest_run_seconds, avg_heart_rate, max_heart_rate)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		sn.UserID, sn.ExerciseID, nullableInt64(sn.RoutineRunID),
		sn.StartedAt.Unix(), nullableUnix(sn.EndedAt),
		sn.Status, nullableInt32(sn.CountCompleted), nullableInt32(sn.CountGoal),
		nullableInt32(sn.DurationSeconds), nullableInt32(sn.Difficulty),
		sn.Notes, sn.ClientID,
		nullableInt32(sn.SetIndex), nullableInt32(sn.SetTotal), nullableFloat64(sn.WeightLb),
		nullableInt32(sn.RPE), nullableInt32(sn.RIR),
		nullableInt32(sn.DistanceMeters), nullableInt32(sn.RunDistanceMeters),
		nullableInt32(sn.RunDurationSeconds), nullableInt32(sn.LongestRunSeconds),
		nullableInt32(sn.AvgHeartRate), nullableInt32(sn.MaxHeartRate))
	if err != nil {
		// Concurrent insert may race; treat unique violation as idempotent return.
		if isUniqueViolation(err) {
			return s.getByClientID(ctx, sn.UserID, sn.ClientID)
		}
		return nil, fmt.Errorf("insert session: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	sn.ID = id
	return sn, nil
}

func (s *sessionStore) List(ctx context.Context, userID int64, f store.SessionFilter) ([]*store.Session, error) {
	defer trackDBOp("select", "sessions", "List")()
	var (
		clauses []string
		args    []any
	)
	clauses = append(clauses, "user_id = ?")
	args = append(args, userID)
	if f.From != nil {
		clauses = append(clauses, "started_at >= ?")
		args = append(args, f.From.Unix())
	}
	if f.To != nil {
		clauses = append(clauses, "started_at < ?")
		args = append(args, f.To.Unix())
	}
	if f.ExerciseID != nil {
		clauses = append(clauses, "exercise_id = ?")
		args = append(args, *f.ExerciseID)
	}
	if f.RoutineRunID != nil {
		clauses = append(clauses, "routine_run_id = ?")
		args = append(args, *f.RoutineRunID)
	}

	q := `SELECT ` + sessionCols + ` FROM sessions WHERE ` + strings.Join(clauses, " AND ") +
		` ORDER BY started_at DESC`
	if f.Limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", f.Limit)
	}

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*store.Session
	for rows.Next() {
		sn, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sn)
	}
	return out, rows.Err()
}

func (s *sessionStore) Get(ctx context.Context, userID, id int64) (*store.Session, error) {
	defer trackDBOp("select", "sessions", "Get")()
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+sessionCols+` FROM sessions WHERE user_id = ? AND id = ?`,
		userID, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, store.ErrNotFound
	}
	return scanSession(rows)
}

func (s *sessionStore) Update(ctx context.Context, userID, id int64, p store.SessionPatch) (*store.Session, error) {
	defer trackDBOp("update", "sessions", "Update")()
	var (
		sets []string
		args []any
	)
	if p.Status != nil {
		sets = append(sets, "status = ?")
		args = append(args, *p.Status)
	}
	if p.CountCompleted != nil {
		sets = append(sets, "count_completed = ?")
		args = append(args, *p.CountCompleted)
	}
	if p.DurationSeconds != nil {
		sets = append(sets, "duration_seconds = ?")
		args = append(args, *p.DurationSeconds)
	}
	if p.Difficulty != nil {
		sets = append(sets, "difficulty = ?")
		args = append(args, *p.Difficulty)
	}
	if p.Notes != nil {
		sets = append(sets, "notes = ?")
		args = append(args, *p.Notes)
	}
	if p.WeightLb != nil {
		sets = append(sets, "weight_lb = ?")
		args = append(args, *p.WeightLb)
	}
	if p.RPE != nil {
		sets = append(sets, "rpe = ?")
		args = append(args, *p.RPE)
	}
	if p.RIR != nil {
		sets = append(sets, "rir = ?")
		args = append(args, *p.RIR)
	}
	if p.DistanceMeters != nil {
		sets = append(sets, "distance_meters = ?")
		args = append(args, *p.DistanceMeters)
	}
	if p.RunDistanceMeters != nil {
		sets = append(sets, "run_distance_meters = ?")
		args = append(args, *p.RunDistanceMeters)
	}
	if p.RunDurationSeconds != nil {
		sets = append(sets, "run_duration_seconds = ?")
		args = append(args, *p.RunDurationSeconds)
	}
	if p.LongestRunSeconds != nil {
		sets = append(sets, "longest_run_seconds = ?")
		args = append(args, *p.LongestRunSeconds)
	}
	if p.AvgHeartRate != nil {
		sets = append(sets, "avg_heart_rate = ?")
		args = append(args, *p.AvgHeartRate)
	}
	if p.MaxHeartRate != nil {
		sets = append(sets, "max_heart_rate = ?")
		args = append(args, *p.MaxHeartRate)
	}
	if p.EndedAt != nil {
		sets = append(sets, "ended_at = ?")
		args = append(args, p.EndedAt.Unix())
	}
	if len(sets) == 0 {
		return s.Get(ctx, userID, id)
	}
	q := `UPDATE sessions SET ` + strings.Join(sets, ", ") + ` WHERE id = ? AND user_id = ?`
	args = append(args, id, userID)
	res, err := s.db.ExecContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("update session: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, store.ErrNotFound
	}
	return s.Get(ctx, userID, id)
}

func (s *sessionStore) Delete(ctx context.Context, userID, id int64) error {
	defer trackDBOp("delete", "sessions", "Delete")()
	res, err := s.db.ExecContext(ctx,
		`DELETE FROM sessions WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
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

func (s *sessionStore) RecentCompletedForExercise(ctx context.Context, userID, exerciseID int64, limit int) ([]*store.Session, error) {
	defer trackDBOp("select", "sessions", "RecentCompletedForExercise")()
	if limit <= 0 {
		limit = 10
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+sessionCols+` FROM sessions
		 WHERE user_id = ? AND exercise_id = ? AND status = 2
		 ORDER BY started_at DESC LIMIT ?`,
		userID, exerciseID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*store.Session
	for rows.Next() {
		sn, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sn)
	}
	return out, rows.Err()
}

func (s *sessionStore) getByClientID(ctx context.Context, userID int64, clientID string) (*store.Session, error) {
	defer trackDBOp("select", "sessions", "getByClientID")()
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+sessionCols+` FROM sessions WHERE user_id = ? AND client_id = ?`,
		userID, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, store.ErrNotFound
	}
	return scanSession(rows)
}

const sessionCols = `id, user_id, exercise_id, routine_run_id, started_at, ended_at, status,
	count_completed, count_goal, duration_seconds, difficulty, notes, client_id,
	set_index, set_total, weight_lb,
	rpe, rir, distance_meters, run_distance_meters, run_duration_seconds,
	longest_run_seconds, avg_heart_rate, max_heart_rate`

func scanSession(rows *sql.Rows) (*store.Session, error) {
	var sn store.Session
	var (
		runID                                               sql.NullInt64
		started                                             int64
		ended                                               sql.NullInt64
		countCompleted, countGoal, durationSecs, difficulty sql.NullInt64
		setIndex, setTotal                                  sql.NullInt64
		weightLb                                            sql.NullFloat64
		rpe, rir                                            sql.NullInt64
		distanceM, runDistanceM, runDurSec, longestRunSec   sql.NullInt64
		avgHr, maxHr                                        sql.NullInt64
	)
	if err := rows.Scan(&sn.ID, &sn.UserID, &sn.ExerciseID, &runID, &started, &ended, &sn.Status,
		&countCompleted, &countGoal, &durationSecs, &difficulty, &sn.Notes, &sn.ClientID,
		&setIndex, &setTotal, &weightLb,
		&rpe, &rir, &distanceM, &runDistanceM, &runDurSec,
		&longestRunSec, &avgHr, &maxHr); err != nil {
		return nil, err
	}
	if setIndex.Valid {
		v := int32(setIndex.Int64)
		sn.SetIndex = &v
	}
	if setTotal.Valid {
		v := int32(setTotal.Int64)
		sn.SetTotal = &v
	}
	if weightLb.Valid {
		v := weightLb.Float64
		sn.WeightLb = &v
	}
	if runID.Valid {
		v := runID.Int64
		sn.RoutineRunID = &v
	}
	sn.StartedAt = time.Unix(started, 0).UTC()
	if ended.Valid {
		ts := time.Unix(ended.Int64, 0).UTC()
		sn.EndedAt = &ts
	}
	if countCompleted.Valid {
		v := int32(countCompleted.Int64)
		sn.CountCompleted = &v
	}
	if countGoal.Valid {
		v := int32(countGoal.Int64)
		sn.CountGoal = &v
	}
	if durationSecs.Valid {
		v := int32(durationSecs.Int64)
		sn.DurationSeconds = &v
	}
	if difficulty.Valid {
		v := int32(difficulty.Int64)
		sn.Difficulty = &v
	}
	if rpe.Valid {
		v := int32(rpe.Int64)
		sn.RPE = &v
	}
	if rir.Valid {
		v := int32(rir.Int64)
		sn.RIR = &v
	}
	if distanceM.Valid {
		v := int32(distanceM.Int64)
		sn.DistanceMeters = &v
	}
	if runDistanceM.Valid {
		v := int32(runDistanceM.Int64)
		sn.RunDistanceMeters = &v
	}
	if runDurSec.Valid {
		v := int32(runDurSec.Int64)
		sn.RunDurationSeconds = &v
	}
	if longestRunSec.Valid {
		v := int32(longestRunSec.Int64)
		sn.LongestRunSeconds = &v
	}
	if avgHr.Valid {
		v := int32(avgHr.Int64)
		sn.AvgHeartRate = &v
	}
	if maxHr.Valid {
		v := int32(maxHr.Int64)
		sn.MaxHeartRate = &v
	}
	return &sn, nil
}

func nullableUnix(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.Unix()
}
