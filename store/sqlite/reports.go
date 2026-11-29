package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/geekgonecrazy/training-log/store"
)

type reportStore struct{ db *sql.DB }

// Rollup returns per-exercise aggregates for sessions whose started_at falls in [from, to).
//
// Status enum mapping (mirrors training.v1.SessionStatus):
//
//	1 = IN_PROGRESS, 2 = COMPLETED, 3 = SKIPPED, 4 = FAILED
//
// AvgDifficulty is computed only over rows that have a non-null difficulty AND status = COMPLETED;
// 0 if no qualifying rows.
func (s *reportStore) Rollup(ctx context.Context, userID int64, from, to time.Time) ([]*store.ExerciseRollup, error) {
	defer trackDBOp("select", "sessions", "Rollup")()
	rows, err := s.db.QueryContext(ctx, `
		SELECT
		  e.id,
		  e.name,
		  e.kind,
		  COUNT(s.id) AS sessions_total,
		  COALESCE(SUM(CASE WHEN s.status = 2 THEN 1 ELSE 0 END), 0) AS sessions_completed,
		  COALESCE(SUM(CASE WHEN s.status = 3 THEN 1 ELSE 0 END), 0) AS sessions_skipped,
		  COALESCE(SUM(CASE WHEN s.status = 4 THEN 1 ELSE 0 END), 0) AS sessions_failed,
		  COALESCE(SUM(CASE WHEN s.status = 2 THEN s.count_completed ELSE 0 END), 0) AS total_count,
		  COALESCE(SUM(CASE WHEN s.status = 2 THEN s.duration_seconds ELSE 0 END), 0) AS total_duration_seconds,
		  COALESCE(AVG(CASE WHEN s.status = 2 AND s.difficulty IS NOT NULL THEN s.difficulty END), 0) AS avg_difficulty,
		  COALESCE(SUM(CASE WHEN s.status = 2 THEN s.distance_meters ELSE 0 END), 0) AS total_distance_meters,
		  COALESCE(AVG(CASE WHEN s.status = 2 AND s.rpe IS NOT NULL THEN s.rpe END), 0) AS avg_rpe
		FROM exercises e
		LEFT JOIN sessions s
		  ON s.exercise_id = e.id
		 AND s.user_id = e.user_id
		 AND s.started_at >= ? AND s.started_at < ?
		WHERE e.user_id = ?
		GROUP BY e.id
		HAVING sessions_total > 0
		ORDER BY e.name COLLATE NOCASE ASC`,
		from.Unix(), to.Unix(), userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*store.ExerciseRollup
	for rows.Next() {
		var r store.ExerciseRollup
		var avgDiff, avgRPE sql.NullFloat64
		if err := rows.Scan(&r.ExerciseID, &r.ExerciseName, &r.Kind,
			&r.SessionsTotal, &r.SessionsCompleted, &r.SessionsSkipped, &r.SessionsFailed,
			&r.TotalCount, &r.TotalDurationSeconds, &avgDiff, &r.TotalDistanceMeters, &avgRPE); err != nil {
			return nil, err
		}
		if avgDiff.Valid {
			r.AvgDifficulty = avgDiff.Float64
		}
		if avgRPE.Valid {
			r.AvgRPE = avgRPE.Float64
		}
		out = append(out, &r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// SupplementRollup returns per-supplement adherence for intakes in [from, to).
//
// Scheduled = the number of days in the range matching the supplement's
// effective schedule: the UNION of its linked routines' weekday schedules,
// or its own days_of_week when it's independent. Adherence = taken /
// scheduled * 100. Includes archived supplements only when they have intakes
// inside the range.
func (s *reportStore) SupplementRollup(ctx context.Context, userID int64, from, to time.Time) ([]*store.SupplementRollup, error) {
	defer trackDBOp("select", "supplements", "SupplementRollup")()

	// Active-during-the-period supplements. Archived ones stay in if they
	// were archived during (or after) the range.
	rows, err := s.db.QueryContext(ctx, `
		SELECT sp.id, sp.name, sp.dosage, sp.unit
		FROM supplements sp
		WHERE sp.user_id = ? AND (sp.archived_at IS NULL OR sp.archived_at >= ?)`,
		userID, from.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*store.SupplementRollup
	byID := map[int64]*store.SupplementRollup{}
	for rows.Next() {
		var r store.SupplementRollup
		if err := rows.Scan(&r.SupplementID, &r.SupplementName, &r.Dosage, &r.Unit); err != nil {
			return nil, err
		}
		byID[r.SupplementID] = &r
		out = append(out, &r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Effective schedule per supplement: OR of linked routines' weekday
	// bitmasks; own days_of_week only when there are no links. Links are
	// routine items with a supplement_id (schema 0010).
	maskBySup := map[int64]int64{}
	lrows, err := s.db.QueryContext(ctx, `
		SELECT ri.supplement_id, COALESCE(ro.days_of_week, 0)
		FROM routine_items ri
		JOIN routines ro ON ro.id = ri.routine_id
		WHERE ro.user_id = ? AND ri.supplement_id IS NOT NULL`, userID)
	if err != nil {
		return nil, err
	}
	defer lrows.Close()
	for lrows.Next() {
		var supID, mask int64
		if err := lrows.Scan(&supID, &mask); err != nil {
			return nil, err
		}
		maskBySup[supID] |= mask
	}
	if err := lrows.Err(); err != nil {
		return nil, err
	}
	ownRows, err := s.db.QueryContext(ctx,
		`SELECT id, days_of_week FROM supplements WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer ownRows.Close()
	for ownRows.Next() {
		var supID, ownMask int64
		if err := ownRows.Scan(&supID, &ownMask); err != nil {
			return nil, err
		}
		if _, linked := maskBySup[supID]; !linked {
			maskBySup[supID] = ownMask
		}
	}
	if err := ownRows.Err(); err != nil {
		return nil, err
	}

	for _, r := range out {
		scheduled := int32(0)
		for d := from; d.Before(to); d = d.AddDate(0, 0, 1) {
			iso := ((int(d.Weekday()) + 6) % 7) // Monday=0..Sunday=6
			if maskBySup[r.SupplementID]&(1<<iso) != 0 {
				scheduled++
			}
		}
		r.Scheduled = scheduled
	}

	// Intake counts inside the period.
	irows, err := s.db.QueryContext(ctx, `
		SELECT supplement_id, status, COUNT(*)
		FROM supplement_intakes
		WHERE user_id = ? AND taken_at >= ? AND taken_at < ?
		GROUP BY supplement_id, status`,
		userID, from.Unix(), to.Unix())
	if err != nil {
		return nil, err
	}
	defer irows.Close()
	for irows.Next() {
		var (
			supID  int64
			status int32
			n      int32
		)
		if err := irows.Scan(&supID, &status, &n); err != nil {
			return nil, err
		}
		r, ok := byID[supID]
		if !ok {
			continue
		}
		switch status {
		case 1: // INTAKE_STATUS_TAKEN
			r.Taken = n
		case 2: // INTAKE_STATUS_SKIPPED
			r.Skipped = n
		}
	}
	if err := irows.Err(); err != nil {
		return nil, err
	}

	for _, r := range out {
		if r.Scheduled > 0 {
			r.AdherencePct = float64(r.Taken) / float64(r.Scheduled) * 100
			if r.AdherencePct > 100 {
				r.AdherencePct = 100
			}
		}
	}

	// Keep only supplements that are scheduled or actually have intakes in
	// the period (drop never-relevant rows).
	filtered := out[:0:0]
	for _, r := range out {
		if r.Scheduled > 0 || r.Taken > 0 || r.Skipped > 0 {
			filtered = append(filtered, r)
		}
	}
	return filtered, nil
}
