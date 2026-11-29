package controllers

import (
	"fmt"
	"time"

	traininglogv1 "github.com/geekgonecrazy/training-log/models/traininglog/v1"
	"github.com/geekgonecrazy/training-log/store"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Helpers to convert between store domain types and proto messages.

func tsFrom(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}
	return timestamppb.New(t)
}

func tsFromPtr(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}

func userToProto(u *store.User) *traininglogv1.User {
	return &traininglogv1.User{
		Id:        u.ID,
		Email:     u.Email,
		Name:      u.Name,
		CreatedAt: tsFrom(u.CreatedAt),
	}
}

func machineToProto(m *store.Machine) *traininglogv1.Machine {
	return &traininglogv1.Machine{
		Id:        m.ID,
		Name:      m.Name,
		Location:  m.Location,
		Notes:     m.Notes,
		CreatedAt: tsFrom(m.CreatedAt),
	}
}

func exerciseToProto(e *store.Exercise) *traininglogv1.Exercise {
	out := &traininglogv1.Exercise{
		Id:           e.ID,
		Name:         e.Name,
		Kind:         traininglogv1.ExerciseKind(e.Kind),
		Instructions: e.Instructions,
		CreatedAt:    tsFrom(e.CreatedAt),
		ArchivedAt:   tsFromPtr(e.ArchivedAt),
	}
	if e.MachineID != nil {
		v := *e.MachineID
		out.MachineId = &v
	}
	if e.GoalCount != nil {
		v := *e.GoalCount
		out.GoalCount = &v
	}
	if e.GoalDurationSeconds != nil {
		v := *e.GoalDurationSeconds
		out.GoalDurationSeconds = &v
	}
	if e.GoalSets != nil {
		v := *e.GoalSets
		out.GoalSets = &v
	}
	if e.GoalWeightLb != nil {
		v := *e.GoalWeightLb
		out.GoalWeightLb = &v
	}
	if e.GoalDistanceMeters != nil {
		v := *e.GoalDistanceMeters
		out.GoalDistanceMeters = &v
	}
	return out
}

func routineToProto(r *store.Routine) *traininglogv1.Routine {
	items := make([]*traininglogv1.RoutineItem, 0, len(r.Items))
	for _, it := range r.Items {
		item := &traininglogv1.RoutineItem{
			Id:        it.ID,
			RoutineId: it.RoutineID,
			Position:  it.Position,
		}
		if it.ExerciseID != 0 {
			v := it.ExerciseID
			item.ExerciseId = &v
		}
		if it.SupplementID != 0 {
			v := it.SupplementID
			item.SupplementId = &v
		}
		items = append(items, item)
	}
	return &traininglogv1.Routine{
		Id:            r.ID,
		Name:          r.Name,
		CreatedAt:     tsFrom(r.CreatedAt),
		ArchivedAt:    tsFromPtr(r.ArchivedAt),
		Items:         items,
		AlternateSets: r.AlternateSets,
		Days:          daysToProto(r.DaysOfWeek),
	}
}

func daysToProto(days []time.Weekday) []traininglogv1.DayOfWeek {
	out := make([]traininglogv1.DayOfWeek, 0, len(days))
	for _, d := range days {
		if d == time.Sunday {
			out = append(out, traininglogv1.DayOfWeek_DAY_OF_WEEK_SUNDAY)
		} else {
			out = append(out, traininglogv1.DayOfWeek(d))
		}
	}
	return out
}

// daysFromProto validates and normalizes scheduled days: values must be in
// 1..7, duplicates are collapsed, and the result is returned in Mon..Sun
// order. Unspecified (0) entries are ignored so an empty list = unscheduled.
func daysFromProto(days []traininglogv1.DayOfWeek) ([]time.Weekday, error) {
	seen := make(map[traininglogv1.DayOfWeek]bool, len(days))
	for _, d := range days {
		if d < 1 || d > 7 {
			return nil, fmt.Errorf("invalid day: %d", d)
		}
		seen[d] = true
	}
	out := make([]time.Weekday, 0, len(seen))
	for d := traininglogv1.DayOfWeek_DAY_OF_WEEK_MONDAY; d <= traininglogv1.DayOfWeek_DAY_OF_WEEK_SUNDAY; d++ {
		if seen[d] {
			out = append(out, time.Weekday(d%7)) // SUNDAY(7) → time.Sunday(0)
		}
	}
	return out, nil
}

func routineRunToProto(r *store.RoutineRun) *traininglogv1.RoutineRun {
	out := &traininglogv1.RoutineRun{
		Id:             r.ID,
		RoutineId:      r.RoutineID,
		StartedAt:      tsFrom(r.StartedAt),
		EndedAt:        tsFromPtr(r.EndedAt),
		CheckpointedAt: tsFromPtr(r.CheckpointedAt),
	}
	if r.Checkpoint != nil {
		out.Checkpoint = runCheckpointToProto(r.Checkpoint)
	}
	if r.OverallRPE != nil {
		v := *r.OverallRPE
		out.OverallRpe = &v
	}
	return out
}

func runCheckpointToProto(cp *store.RunCheckpoint) *traininglogv1.RoutineRunCheckpoint {
	out := &traininglogv1.RoutineRunCheckpoint{
		Cursor:         cp.Cursor,
		Phase:          cp.Phase,
		ElapsedSeconds: cp.ElapsedSeconds,
		ActualCount:    cp.ActualCount,
		Note:           cp.Note,
	}
	for _, it := range cp.Items {
		out.Items = append(out.Items, &traininglogv1.RoutineItemState{
			SetsDone:  it.SetsDone,
			TotalSets: it.TotalSets,
			Skipped:   it.Skipped,
		})
	}
	out.SetStartedAt = tsFromPtr(cp.SetStartedAt)
	if cp.ActualWeightLb != nil {
		v := *cp.ActualWeightLb
		out.ActualWeightLb = &v
	}
	return out
}

func runCheckpointFromProto(cp *traininglogv1.RoutineRunCheckpoint) *store.RunCheckpoint {
	out := &store.RunCheckpoint{
		Cursor:         cp.GetCursor(),
		Phase:          cp.GetPhase(),
		ElapsedSeconds: cp.GetElapsedSeconds(),
		ActualCount:    cp.GetActualCount(),
		Note:           cp.GetNote(),
	}
	for _, it := range cp.GetItems() {
		out.Items = append(out.Items, &store.RunItemState{
			SetsDone:  it.GetSetsDone(),
			TotalSets: it.GetTotalSets(),
			Skipped:   it.GetSkipped(),
		})
	}
	if cp.SetStartedAt != nil {
		t := cp.GetSetStartedAt().AsTime()
		out.SetStartedAt = &t
	}
	if cp.ActualWeightLb != nil {
		v := *cp.ActualWeightLb
		out.ActualWeightLb = &v
	}
	return out
}

func supplementToProto(s *store.Supplement) *traininglogv1.Supplement {
	out := &traininglogv1.Supplement{
		Id:                s.ID,
		Name:              s.Name,
		Dosage:            s.Dosage,
		Unit:              s.Unit,
		Instructions:      s.Instructions,
		Days:              daysToProto(s.DaysOfWeek),
		Timing:            traininglogv1.SupplementTiming(s.Timing),
		CustomTimingLabel: s.CustomTimingLabel,
		CreatedAt:         tsFrom(s.CreatedAt),
		ArchivedAt:        tsFromPtr(s.ArchivedAt),
	}
	for _, rid := range s.RoutineIDs {
		out.RoutineIds = append(out.RoutineIds, rid)
	}
	return out
}

func intakeToProto(i *store.SupplementIntake) *traininglogv1.SupplementIntake {
	return &traininglogv1.SupplementIntake{
		Id:           i.ID,
		SupplementId: i.SupplementID,
		Status:       traininglogv1.IntakeStatus(i.Status),
		Dosage:       i.Dosage,
		TakenAt:      tsFrom(i.TakenAt),
		ClientId:     i.ClientID,
	}
}

func supplementRollupToProto(r *store.SupplementRollup) *traininglogv1.SupplementRollup {
	return &traininglogv1.SupplementRollup{
		SupplementId:   r.SupplementID,
		SupplementName: r.SupplementName,
		Dosage:         r.Dosage,
		Unit:           r.Unit,
		Scheduled:      r.Scheduled,
		Taken:          r.Taken,
		Skipped:        r.Skipped,
		AdherencePct:   r.AdherencePct,
	}
}

func sessionToProto(s *store.Session) *traininglogv1.Session {
	out := &traininglogv1.Session{
		Id:         s.ID,
		ExerciseId: s.ExerciseID,
		StartedAt:  tsFrom(s.StartedAt),
		EndedAt:    tsFromPtr(s.EndedAt),
		Status:     traininglogv1.SessionStatus(s.Status),
		Notes:      s.Notes,
		ClientId:   s.ClientID,
	}
	if s.RoutineRunID != nil {
		v := *s.RoutineRunID
		out.RoutineRunId = &v
	}
	if s.CountCompleted != nil {
		v := *s.CountCompleted
		out.CountCompleted = &v
	}
	if s.CountGoal != nil {
		v := *s.CountGoal
		out.CountGoal = &v
	}
	if s.DurationSeconds != nil {
		v := *s.DurationSeconds
		out.DurationSeconds = &v
	}
	if s.Difficulty != nil {
		d := traininglogv1.Difficulty(*s.Difficulty)
		out.Difficulty = &d
	}
	if s.SetIndex != nil {
		v := *s.SetIndex
		out.SetIndex = &v
	}
	if s.SetTotal != nil {
		v := *s.SetTotal
		out.SetTotal = &v
	}
	if s.WeightLb != nil {
		v := *s.WeightLb
		out.WeightLb = &v
	}
	if s.RPE != nil {
		v := *s.RPE
		out.Rpe = &v
	}
	if s.RIR != nil {
		v := *s.RIR
		out.Rir = &v
	}
	if s.DistanceMeters != nil {
		v := *s.DistanceMeters
		out.DistanceMeters = &v
	}
	if s.RunDistanceMeters != nil {
		v := *s.RunDistanceMeters
		out.RunDistanceMeters = &v
	}
	if s.RunDurationSeconds != nil {
		v := *s.RunDurationSeconds
		out.RunDurationSeconds = &v
	}
	if s.LongestRunSeconds != nil {
		v := *s.LongestRunSeconds
		out.LongestRunSeconds = &v
	}
	if s.AvgHeartRate != nil {
		v := *s.AvgHeartRate
		out.AvgHeartRate = &v
	}
	if s.MaxHeartRate != nil {
		v := *s.MaxHeartRate
		out.MaxHeartRate = &v
	}
	return out
}
