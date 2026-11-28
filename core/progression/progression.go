// Package progression decides whether a user is "ready to bump" the goal
// of a goal-based exercise (timed or counted) based on recent session history.
//
// Heuristic: if the most recent N completed sessions all hit the goal AND the
// difficulty was Easy or Moderate, surface a suggestion. The suggestion is a
// recommendation only — the user manually applies it.
package progression

import (
	"context"
	"fmt"

	traininglogv1 "github.com/geekgonecrazy/training-log/models/traininglog/v1"
	"github.com/geekgonecrazy/training-log/store"
)

// DefaultWindow is the number of recent completed sessions considered.
const DefaultWindow = 3

type Suggester struct {
	Store  store.Store
	Window int
}

func New(s store.Store) *Suggester {
	return &Suggester{Store: s, Window: DefaultWindow}
}

func (s *Suggester) ListSuggestions(ctx context.Context, userID int64) ([]*traininglogv1.ProgressionSuggestion, error) {
	exs, err := s.Store.Exercises().List(ctx, userID, false)
	if err != nil {
		return nil, err
	}
	var out []*traininglogv1.ProgressionSuggestion
	for _, e := range exs {
		switch e.Kind {
		case int32(traininglogv1.ExerciseKind_EXERCISE_KIND_COUNTED),
			int32(traininglogv1.ExerciseKind_EXERCISE_KIND_TIMED),
			int32(traininglogv1.ExerciseKind_EXERCISE_KIND_RUN):
			// only goal-based kinds get suggestions
		default:
			continue
		}

		recent, err := s.Store.Sessions().RecentCompletedForExercise(ctx, userID, e.ID, s.Window)
		if err != nil {
			return nil, err
		}
		if len(recent) < s.Window {
			continue
		}

		ok := true
		for _, sn := range recent {
			if sn.Difficulty == nil {
				ok = false
				break
			}
			d := *sn.Difficulty
			if d != int32(traininglogv1.Difficulty_DIFFICULTY_EASY) &&
				d != int32(traininglogv1.Difficulty_DIFFICULTY_MODERATE) {
				ok = false
				break
			}
			// High perceived effort at the same workload means it isn't
			// getting easier yet — hold the goal.
			if sn.RPE != nil && *sn.RPE >= 8 {
				ok = false
				break
			}
			if !metGoal(e, sn) {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}

		sug := &traininglogv1.ProgressionSuggestion{
			ExerciseId:         e.ID,
			ExerciseName:       e.Name,
			Kind:               traininglogv1.ExerciseKind(e.Kind),
			SupportingSessions: int32(len(recent)),
		}
		switch traininglogv1.ExerciseKind(e.Kind) {
		case traininglogv1.ExerciseKind_EXERCISE_KIND_COUNTED:
			if e.GoalCount != nil {
				cur := *e.GoalCount
				sug.CurrentGoalCount = &cur
				bump := bumpCount(cur)
				sug.Recommendation = fmt.Sprintf("+%d reps (try %d)", bump, cur+bump)
			} else {
				sug.Recommendation = "Set a goal count and try bumping it next session"
			}
		case traininglogv1.ExerciseKind_EXERCISE_KIND_TIMED:
			if e.GoalDurationSeconds != nil {
				cur := *e.GoalDurationSeconds
				sug.CurrentGoalDurationSeconds = &cur
				bump := bumpDuration(cur)
				sug.Recommendation = fmt.Sprintf("+%ds (try %ds)", bump, cur+bump)
			} else {
				sug.Recommendation = "Set a goal duration and try bumping it next session"
			}
		case traininglogv1.ExerciseKind_EXERCISE_KIND_RUN:
			// Distance goal first; fall back to duration (run/walk timers).
			if e.GoalDistanceMeters != nil {
				cur := *e.GoalDistanceMeters
				sug.CurrentGoalDistanceMeters = &cur
				bump := bumpDistance(cur)
				sug.Recommendation = fmt.Sprintf("+%.1f km (try %.1f km)", float64(bump)/1000, float64(cur+bump)/1000)
			} else if e.GoalDurationSeconds != nil {
				cur := *e.GoalDurationSeconds
				sug.CurrentGoalDurationSeconds = &cur
				bump := bumpDuration(cur)
				sug.Recommendation = fmt.Sprintf("+%ds (try %ds)", bump, cur+bump)
			} else {
				sug.Recommendation = "Set a distance or duration goal and try bumping it next session"
			}
		}
		out = append(out, sug)
	}
	return out, nil
}

func metGoal(e *store.Exercise, sn *store.Session) bool {
	switch traininglogv1.ExerciseKind(e.Kind) {
	case traininglogv1.ExerciseKind_EXERCISE_KIND_COUNTED:
		if e.GoalCount == nil || sn.CountCompleted == nil {
			return false
		}
		return *sn.CountCompleted >= *e.GoalCount
	case traininglogv1.ExerciseKind_EXERCISE_KIND_TIMED:
		if e.GoalDurationSeconds == nil || sn.DurationSeconds == nil {
			return false
		}
		return *sn.DurationSeconds >= *e.GoalDurationSeconds
	case traininglogv1.ExerciseKind_EXERCISE_KIND_RUN:
		// Every goal that's set must be met (duration, distance, or both).
		if e.GoalDurationSeconds != nil && (sn.DurationSeconds == nil || *sn.DurationSeconds < *e.GoalDurationSeconds) {
			return false
		}
		if e.GoalDistanceMeters != nil && (sn.DistanceMeters == nil || *sn.DistanceMeters < *e.GoalDistanceMeters) {
			return false
		}
		return e.GoalDurationSeconds != nil || e.GoalDistanceMeters != nil
	}
	return false
}

func bumpCount(cur int32) int32 {
	switch {
	case cur < 10:
		return 1
	case cur < 30:
		return 2
	case cur < 60:
		return 5
	default:
		return 10
	}
}

func bumpDuration(cur int32) int32 {
	switch {
	case cur < 30:
		return 5
	case cur < 120:
		return 10
	case cur < 300:
		return 30
	default:
		return 60
	}
}

// bumpDistance returns a sensible distance bump in meters (~0.4-1.6 km).
func bumpDistance(curMeters int32) int32 {
	switch {
	case curMeters < 3000:
		return 400
	case curMeters < 10000:
		return 800
	default:
		return 1600
	}
}
