package controllers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/geekgonecrazy/training-log/core/auth"
	traininglogv1 "github.com/geekgonecrazy/training-log/models/traininglog/v1"
	"github.com/geekgonecrazy/training-log/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TrainingController implements traininglogv1.TrainingServiceServer.
type TrainingController struct {
	traininglogv1.UnimplementedTrainingServiceServer
	Store store.Store
	Now   func() time.Time
}

func NewTrainingController(s store.Store) *TrainingController {
	return &TrainingController{Store: s, Now: time.Now}
}

// --- Machines ---

func (c *TrainingController) ListMachines(ctx context.Context, _ *traininglogv1.ListMachinesRequest) (*traininglogv1.ListMachinesResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	ms, err := c.Store.Machines().List(ctx, uid)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list machines: %v", err)
	}
	out := make([]*traininglogv1.Machine, 0, len(ms))
	for _, m := range ms {
		out = append(out, machineToProto(m))
	}
	return &traininglogv1.ListMachinesResponse{Machines: out}, nil
}

func (c *TrainingController) GetMachine(ctx context.Context, req *traininglogv1.GetMachineRequest) (*traininglogv1.GetMachineResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	m, err := c.Store.Machines().Get(ctx, uid, req.GetId())
	if err != nil {
		return nil, mapStoreErr(err, "machine")
	}
	return &traininglogv1.GetMachineResponse{Machine: machineToProto(m)}, nil
}

func (c *TrainingController) CreateMachine(ctx context.Context, req *traininglogv1.CreateMachineRequest) (*traininglogv1.CreateMachineResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	m := &store.Machine{
		UserID:   uid,
		Name:     req.GetName(),
		Location: req.GetLocation(),
		Notes:    req.GetNotes(),
	}
	if _, err := c.Store.Machines().Create(ctx, m); err != nil {
		return nil, status.Errorf(codes.Internal, "create machine: %v", err)
	}
	return &traininglogv1.CreateMachineResponse{Machine: machineToProto(m)}, nil
}

func (c *TrainingController) UpdateMachine(ctx context.Context, req *traininglogv1.UpdateMachineRequest) (*traininglogv1.UpdateMachineResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	m := &store.Machine{
		ID:       req.GetId(),
		UserID:   uid,
		Name:     req.GetName(),
		Location: req.GetLocation(),
		Notes:    req.GetNotes(),
	}
	if err := c.Store.Machines().Update(ctx, m); err != nil {
		return nil, mapStoreErr(err, "machine")
	}
	updated, err := c.Store.Machines().Get(ctx, uid, m.ID)
	if err != nil {
		return nil, mapStoreErr(err, "machine")
	}
	return &traininglogv1.UpdateMachineResponse{Machine: machineToProto(updated)}, nil
}

func (c *TrainingController) DeleteMachine(ctx context.Context, req *traininglogv1.DeleteMachineRequest) (*traininglogv1.DeleteMachineResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	if err := c.Store.Machines().Delete(ctx, uid, req.GetId()); err != nil {
		return nil, mapStoreErr(err, "machine")
	}
	return &traininglogv1.DeleteMachineResponse{}, nil
}

// --- Exercises ---

func (c *TrainingController) ListExercises(ctx context.Context, req *traininglogv1.ListExercisesRequest) (*traininglogv1.ListExercisesResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	es, err := c.Store.Exercises().List(ctx, uid, req.GetIncludeArchived())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list exercises: %v", err)
	}
	out := make([]*traininglogv1.Exercise, 0, len(es))
	for _, e := range es {
		out = append(out, exerciseToProto(e))
	}
	return &traininglogv1.ListExercisesResponse{Exercises: out}, nil
}

func (c *TrainingController) GetExercise(ctx context.Context, req *traininglogv1.GetExerciseRequest) (*traininglogv1.GetExerciseResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	e, err := c.Store.Exercises().Get(ctx, uid, req.GetId())
	if err != nil {
		return nil, mapStoreErr(err, "exercise")
	}
	return &traininglogv1.GetExerciseResponse{Exercise: exerciseToProto(e)}, nil
}

func (c *TrainingController) CreateExercise(ctx context.Context, req *traininglogv1.CreateExerciseRequest) (*traininglogv1.CreateExerciseResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	if req.GetKind() == traininglogv1.ExerciseKind_EXERCISE_KIND_UNSPECIFIED {
		return nil, status.Error(codes.InvalidArgument, "kind is required")
	}
	e := &store.Exercise{
		UserID:       uid,
		Name:         req.GetName(),
		Kind:         int32(req.GetKind()),
		Instructions: req.GetInstructions(),
	}
	if req.MachineId != nil {
		v := *req.MachineId
		e.MachineID = &v
	}
	if req.GoalCount != nil {
		v := *req.GoalCount
		e.GoalCount = &v
	}
	if req.GoalDurationSeconds != nil {
		v := *req.GoalDurationSeconds
		e.GoalDurationSeconds = &v
	}
	if req.GoalSets != nil {
		v := *req.GoalSets
		e.GoalSets = &v
	}
	if req.GoalWeightLb != nil {
		v := *req.GoalWeightLb
		e.GoalWeightLb = &v
	}
	if req.GoalDistanceMeters != nil {
		v := *req.GoalDistanceMeters
		e.GoalDistanceMeters = &v
	}
	if _, err := c.Store.Exercises().Create(ctx, e); err != nil {
		return nil, status.Errorf(codes.Internal, "create exercise: %v", err)
	}
	return &traininglogv1.CreateExerciseResponse{Exercise: exerciseToProto(e)}, nil
}

func (c *TrainingController) UpdateExercise(ctx context.Context, req *traininglogv1.UpdateExerciseRequest) (*traininglogv1.UpdateExerciseResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	e := &store.Exercise{
		ID:           req.GetId(),
		UserID:       uid,
		Name:         req.GetName(),
		Kind:         int32(req.GetKind()),
		Instructions: req.GetInstructions(),
	}
	if req.MachineId != nil {
		v := *req.MachineId
		e.MachineID = &v
	}
	if req.GoalCount != nil {
		v := *req.GoalCount
		e.GoalCount = &v
	}
	if req.GoalDurationSeconds != nil {
		v := *req.GoalDurationSeconds
		e.GoalDurationSeconds = &v
	}
	if req.GoalSets != nil {
		v := *req.GoalSets
		e.GoalSets = &v
	}
	if req.GoalWeightLb != nil {
		v := *req.GoalWeightLb
		e.GoalWeightLb = &v
	}
	if req.GoalDistanceMeters != nil {
		v := *req.GoalDistanceMeters
		e.GoalDistanceMeters = &v
	}
	if err := c.Store.Exercises().Update(ctx, e); err != nil {
		return nil, mapStoreErr(err, "exercise")
	}
	updated, err := c.Store.Exercises().Get(ctx, uid, e.ID)
	if err != nil {
		return nil, mapStoreErr(err, "exercise")
	}
	return &traininglogv1.UpdateExerciseResponse{Exercise: exerciseToProto(updated)}, nil
}

func (c *TrainingController) ArchiveExercise(ctx context.Context, req *traininglogv1.ArchiveExerciseRequest) (*traininglogv1.ArchiveExerciseResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	if err := c.Store.Exercises().Archive(ctx, uid, req.GetId(), c.Now()); err != nil {
		return nil, mapStoreErr(err, "exercise")
	}
	return &traininglogv1.ArchiveExerciseResponse{}, nil
}

// --- Routines ---

func (c *TrainingController) ListRoutines(ctx context.Context, req *traininglogv1.ListRoutinesRequest) (*traininglogv1.ListRoutinesResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	rs, err := c.Store.Routines().List(ctx, uid, req.GetIncludeArchived())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list routines: %v", err)
	}
	out := make([]*traininglogv1.Routine, 0, len(rs))
	for _, r := range rs {
		out = append(out, routineToProto(r))
	}
	return &traininglogv1.ListRoutinesResponse{Routines: out}, nil
}

func (c *TrainingController) GetRoutine(ctx context.Context, req *traininglogv1.GetRoutineRequest) (*traininglogv1.GetRoutineResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	r, err := c.Store.Routines().Get(ctx, uid, req.GetId())
	if err != nil {
		return nil, mapStoreErr(err, "routine")
	}
	return &traininglogv1.GetRoutineResponse{Routine: routineToProto(r)}, nil
}

func (c *TrainingController) CreateRoutine(ctx context.Context, req *traininglogv1.CreateRoutineRequest) (*traininglogv1.CreateRoutineResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	days, err := daysFromProto(req.GetDays())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	items, err := c.itemsFromProto(ctx, uid, req.GetItems())
	if err != nil {
		return nil, err
	}
	r, err := c.Store.Routines().Create(ctx, uid, req.GetName(), items, req.GetAlternateSets(), days)
	if err != nil {
		return nil, mapStoreErr(err, "routine")
	}
	return &traininglogv1.CreateRoutineResponse{Routine: routineToProto(r)}, nil
}

func (c *TrainingController) UpdateRoutine(ctx context.Context, req *traininglogv1.UpdateRoutineRequest) (*traininglogv1.UpdateRoutineResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	var items []store.RoutineItemInput
	if len(req.GetItems()) > 0 {
		items, err = c.itemsFromProto(ctx, uid, req.GetItems())
		if err != nil {
			return nil, err
		}
	}
	days, err := daysFromProto(req.GetDays())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	r, err := c.Store.Routines().Update(ctx, uid, req.GetId(), req.GetName(), items, req.GetAlternateSets(), days)
	if err != nil {
		return nil, mapStoreErr(err, "routine")
	}
	return &traininglogv1.UpdateRoutineResponse{Routine: routineToProto(r)}, nil
}

// itemsFromProto validates ordered routine items: each must reference
// exactly one of an exercise or a supplement, and both must belong to the
// user.
func (c *TrainingController) itemsFromProto(ctx context.Context, uid int64, items []*traininglogv1.RoutineItemInput) ([]store.RoutineItemInput, error) {
	out := make([]store.RoutineItemInput, 0, len(items))
	for i, it := range items {
		ex, sup := it.GetExerciseId(), it.GetSupplementId()
		if (ex == 0) == (sup == 0) {
			return nil, status.Errorf(codes.InvalidArgument, "item %d: exactly one of exercise_id or supplement_id is required", i+1)
		}
		if ex != 0 {
			if _, err := c.Store.Exercises().Get(ctx, uid, ex); err != nil {
				return nil, mapStoreErr(err, "exercise")
			}
		}
		if sup != 0 {
			if _, err := c.Store.Supplements().Get(ctx, uid, sup); err != nil {
				return nil, mapStoreErr(err, "supplement")
			}
		}
		out = append(out, store.RoutineItemInput{ExerciseID: ex, SupplementID: sup})
	}
	return out, nil
}

func (c *TrainingController) ArchiveRoutine(ctx context.Context, req *traininglogv1.ArchiveRoutineRequest) (*traininglogv1.ArchiveRoutineResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	if err := c.Store.Routines().Archive(ctx, uid, req.GetId(), c.Now()); err != nil {
		return nil, mapStoreErr(err, "routine")
	}
	return &traininglogv1.ArchiveRoutineResponse{}, nil
}

func (c *TrainingController) StartRoutine(ctx context.Context, req *traininglogv1.StartRoutineRequest) (*traininglogv1.StartRoutineResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	run, err := c.Store.Routines().StartRun(ctx, uid, req.GetRoutineId(), c.Now())
	if err != nil {
		return nil, mapStoreErr(err, "routine")
	}
	return &traininglogv1.StartRoutineResponse{Run: routineRunToProto(run)}, nil
}

func (c *TrainingController) EndRoutineRun(ctx context.Context, req *traininglogv1.EndRoutineRunRequest) (*traininglogv1.EndRoutineRunResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	if err := validateRPE(req.OverallRpe); err != nil {
		return nil, err
	}
	run, err := c.Store.Routines().EndRun(ctx, uid, req.GetRunId(), c.Now(), req.OverallRpe)
	if err != nil {
		return nil, mapStoreErr(err, "routine run")
	}
	return &traininglogv1.EndRoutineRunResponse{Run: routineRunToProto(run)}, nil
}

// validateRPE checks an optional perceived-effort rating (1-10).
func validateRPE(rpe *int32) error {
	if rpe != nil && (*rpe < 1 || *rpe > 10) {
		return status.Error(codes.InvalidArgument, "rpe must be 1-10")
	}
	return nil
}

// validateRunAndEffort sanity-checks the optional run/effort fields on
// session log/update requests. durationSec is the total session duration,
// which the running portion must not exceed.
func validateRunAndEffort(durationSec, rpe, rir, distanceM, runDistanceM, runDurSec, longestRunSec, avgHr, maxHr *int32) error {
	if err := validateRPE(rpe); err != nil {
		return err
	}
	if rir != nil && (*rir < 0 || *rir > 20) {
		return status.Error(codes.InvalidArgument, "rir must be 0-20")
	}
	for _, p := range []*int32{durationSec, runDurSec, longestRunSec, distanceM, runDistanceM} {
		if p != nil && *p < 0 {
			return status.Error(codes.InvalidArgument, "durations and distances must be non-negative")
		}
	}
	for _, p := range []*int32{avgHr, maxHr} {
		if p != nil && (*p < 40 || *p > 300) {
			return status.Error(codes.InvalidArgument, "heart rate looks wrong")
		}
	}
	if runDistanceM != nil && distanceM != nil && *runDistanceM > *distanceM {
		return status.Error(codes.InvalidArgument, "running distance can't exceed total distance")
	}
	if runDurSec != nil && durationSec != nil && *runDurSec > *durationSec {
		return status.Error(codes.InvalidArgument, "running duration can't exceed total duration")
	}
	return nil
}

func (c *TrainingController) GetRoutineRun(ctx context.Context, req *traininglogv1.GetRoutineRunRequest) (*traininglogv1.GetRoutineRunResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	if req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	run, err := c.Store.Routines().GetRun(ctx, uid, req.GetId())
	if err != nil {
		return nil, mapStoreErr(err, "routine run")
	}
	return &traininglogv1.GetRoutineRunResponse{Run: routineRunToProto(run)}, nil
}

// ListActiveRuns reports in-progress routine runs (ended_at IS NULL) — how a
// client or AI agent discovers a workout to resume.
func (c *TrainingController) ListActiveRuns(ctx context.Context, _ *traininglogv1.ListActiveRunsRequest) (*traininglogv1.ListActiveRunsResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	runs, err := c.Store.Routines().ListActiveRuns(ctx, uid)
	if err != nil {
		return nil, mapStoreErr(err, "routine runs")
	}
	resp := &traininglogv1.ListActiveRunsResponse{}
	for _, r := range runs {
		resp.Runs = append(resp.Runs, &traininglogv1.ActiveRoutineRun{
			Run:         routineRunToProto(r.Run),
			RoutineName: r.RoutineName,
		})
	}
	return resp, nil
}

func (c *TrainingController) CheckpointRun(ctx context.Context, req *traininglogv1.CheckpointRunRequest) (*traininglogv1.CheckpointRunResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	if req.GetRunId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "run_id is required")
	}
	cp := req.GetCheckpoint()
	if cp == nil {
		return nil, status.Error(codes.InvalidArgument, "checkpoint is required")
	}
	if cp.GetCursor() < -1 {
		return nil, status.Error(codes.InvalidArgument, "cursor out of range")
	}
	switch cp.GetPhase() {
	case "ready", "running", "awaiting_difficulty":
	default:
		return nil, status.Error(codes.InvalidArgument, "unknown phase")
	}

	run, err := c.Store.Routines().CheckpointRun(ctx, uid, req.GetRunId(), runCheckpointFromProto(cp), c.Now())
	if err != nil {
		return nil, mapStoreErr(err, "routine run")
	}
	return &traininglogv1.CheckpointRunResponse{Run: routineRunToProto(run)}, nil
}

// --- Sessions ---

func (c *TrainingController) LogSession(ctx context.Context, req *traininglogv1.LogSessionRequest) (*traininglogv1.LogSessionResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	if req.GetClientId() == "" {
		return nil, status.Error(codes.InvalidArgument, "client_id is required")
	}
	if req.GetExerciseId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "exercise_id is required")
	}

	// Verify exercise belongs to this user before logging against it.
	if _, err := c.Store.Exercises().Get(ctx, uid, req.GetExerciseId()); err != nil {
		return nil, mapStoreErr(err, "exercise")
	}
	// Same for the routine run, if present.
	if req.RoutineRunId != nil {
		if _, err := c.Store.Routines().GetRun(ctx, uid, *req.RoutineRunId); err != nil {
			return nil, mapStoreErr(err, "routine run")
		}
	}
	if err := validateRunAndEffort(req.DurationSeconds, req.Rpe, req.Rir,
		req.DistanceMeters, req.RunDistanceMeters, req.RunDurationSeconds,
		req.LongestRunSeconds, req.AvgHeartRate, req.MaxHeartRate); err != nil {
		return nil, err
	}

	sn := &store.Session{
		UserID:             uid,
		ExerciseID:         req.GetExerciseId(),
		StartedAt:          req.GetStartedAt().AsTime(),
		Status:             int32(req.GetStatus()),
		Notes:              req.GetNotes(),
		ClientID:           req.GetClientId(),
		RPE:                req.Rpe,
		RIR:                req.Rir,
		DistanceMeters:     req.DistanceMeters,
		RunDistanceMeters:  req.RunDistanceMeters,
		RunDurationSeconds: req.RunDurationSeconds,
		LongestRunSeconds:  req.LongestRunSeconds,
		AvgHeartRate:       req.AvgHeartRate,
		MaxHeartRate:       req.MaxHeartRate,
	}
	if req.RoutineRunId != nil {
		v := *req.RoutineRunId
		sn.RoutineRunID = &v
	}
	if req.EndedAt != nil {
		t := req.EndedAt.AsTime()
		sn.EndedAt = &t
	}
	if req.CountCompleted != nil {
		v := *req.CountCompleted
		sn.CountCompleted = &v
	}
	if req.CountGoal != nil {
		v := *req.CountGoal
		sn.CountGoal = &v
	}
	if req.DurationSeconds != nil {
		v := *req.DurationSeconds
		sn.DurationSeconds = &v
	}
	if req.Difficulty != nil {
		d := int32(*req.Difficulty)
		sn.Difficulty = &d
	}
	if req.SetIndex != nil {
		v := *req.SetIndex
		sn.SetIndex = &v
	}
	if req.SetTotal != nil {
		v := *req.SetTotal
		sn.SetTotal = &v
	}
	if req.WeightLb != nil {
		v := *req.WeightLb
		sn.WeightLb = &v
	}

	logged, err := c.Store.Sessions().Log(ctx, sn)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "log session: %v", err)
	}
	return &traininglogv1.LogSessionResponse{Session: sessionToProto(logged)}, nil
}

func (c *TrainingController) UpdateSession(ctx context.Context, req *traininglogv1.UpdateSessionRequest) (*traininglogv1.UpdateSessionResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	if req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	var p store.SessionPatch
	if req.Status != nil {
		v := int32(*req.Status)
		p.Status = &v
	}
	if req.CountCompleted != nil {
		v := *req.CountCompleted
		p.CountCompleted = &v
	}
	if req.DurationSeconds != nil {
		v := *req.DurationSeconds
		p.DurationSeconds = &v
	}
	if req.Difficulty != nil {
		v := int32(*req.Difficulty)
		p.Difficulty = &v
	}
	if req.Notes != nil {
		v := *req.Notes
		p.Notes = &v
	}
	if req.WeightLb != nil {
		v := *req.WeightLb
		p.WeightLb = &v
	}
	if err := validateRunAndEffort(req.DurationSeconds, req.Rpe, req.Rir,
		req.DistanceMeters, req.RunDistanceMeters, req.RunDurationSeconds,
		req.LongestRunSeconds, req.AvgHeartRate, req.MaxHeartRate); err != nil {
		return nil, err
	}
	p.RPE = req.Rpe
	p.RIR = req.Rir
	p.DistanceMeters = req.DistanceMeters
	p.RunDistanceMeters = req.RunDistanceMeters
	p.RunDurationSeconds = req.RunDurationSeconds
	p.LongestRunSeconds = req.LongestRunSeconds
	p.AvgHeartRate = req.AvgHeartRate
	p.MaxHeartRate = req.MaxHeartRate
	if req.EndedAt != nil {
		t := req.GetEndedAt().AsTime()
		p.EndedAt = &t
	}
	updated, err := c.Store.Sessions().Update(ctx, uid, req.GetId(), p)
	if err != nil {
		return nil, mapStoreErr(err, "session")
	}
	return &traininglogv1.UpdateSessionResponse{Session: sessionToProto(updated)}, nil
}

func (c *TrainingController) DeleteSession(ctx context.Context, req *traininglogv1.DeleteSessionRequest) (*traininglogv1.DeleteSessionResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	if req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	if err := c.Store.Sessions().Delete(ctx, uid, req.GetId()); err != nil {
		return nil, mapStoreErr(err, "session")
	}
	return &traininglogv1.DeleteSessionResponse{}, nil
}

func (c *TrainingController) ListSessions(ctx context.Context, req *traininglogv1.ListSessionsRequest) (*traininglogv1.ListSessionsResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	f := store.SessionFilter{Limit: req.GetLimit()}
	if req.From != nil {
		t := req.From.AsTime()
		f.From = &t
	}
	if req.To != nil {
		t := req.To.AsTime()
		f.To = &t
	}
	if req.ExerciseId != nil {
		v := *req.ExerciseId
		f.ExerciseID = &v
	}
	if req.RoutineRunId != nil {
		v := *req.RoutineRunId
		f.RoutineRunID = &v
	}

	ss, err := c.Store.Sessions().List(ctx, uid, f)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list sessions: %v", err)
	}
	out := make([]*traininglogv1.Session, 0, len(ss))
	for _, s := range ss {
		out = append(out, sessionToProto(s))
	}
	return &traininglogv1.ListSessionsResponse{Sessions: out}, nil
}

// --- Reports ---

func (c *TrainingController) GetWeeklyReport(ctx context.Context, req *traininglogv1.GetWeeklyReportRequest) (*traininglogv1.GetWeeklyReportResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	week := req.GetWeek()
	if week == "" {
		y, w := c.Now().UTC().ISOWeek()
		week = fmt.Sprintf("%04d-W%02d", y, w)
	}
	from, to, err := isoWeekRange(week)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%v", err)
	}
	rollups, err := c.Store.Reports().Rollup(ctx, uid, from, to)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "rollup: %v", err)
	}
	supplementRollups, err := c.Store.Reports().SupplementRollup(ctx, uid, from, to)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "supplement rollup: %v", err)
	}
	return &traininglogv1.GetWeeklyReportResponse{Report: &traininglogv1.PeriodReport{
		Period:            week,
		Rollups:           rollupsToProto(rollups),
		SupplementRollups: supplementRollupsToProto(supplementRollups),
	}}, nil
}

func (c *TrainingController) GetMonthlyReport(ctx context.Context, req *traininglogv1.GetMonthlyReportRequest) (*traininglogv1.GetMonthlyReportResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	month := req.GetMonth()
	if month == "" {
		t := c.Now().UTC()
		month = fmt.Sprintf("%04d-%02d", t.Year(), int(t.Month()))
	}
	from, to, err := monthRange(month)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%v", err)
	}
	rollups, err := c.Store.Reports().Rollup(ctx, uid, from, to)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "rollup: %v", err)
	}
	supplementRollups, err := c.Store.Reports().SupplementRollup(ctx, uid, from, to)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "supplement rollup: %v", err)
	}
	return &traininglogv1.GetMonthlyReportResponse{Report: &traininglogv1.PeriodReport{
		Period:            month,
		Rollups:           rollupsToProto(rollups),
		SupplementRollups: supplementRollupsToProto(supplementRollups),
	}}, nil
}

// --- helpers ---

func userID(ctx context.Context) (int64, error) {
	uid, err := auth.UserIDFromContext(ctx)
	if err != nil {
		return 0, status.Error(codes.Unauthenticated, "not signed in")
	}
	return uid, nil
}

func mapStoreErr(err error, kind string) error {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return status.Errorf(codes.NotFound, "%s not found", kind)
	case errors.Is(err, store.ErrConflict):
		return status.Errorf(codes.AlreadyExists, "%s conflict", kind)
	case errors.Is(err, store.ErrForbidden):
		return status.Errorf(codes.PermissionDenied, "%s forbidden", kind)
	default:
		return status.Errorf(codes.Internal, "%s: %v", kind, err)
	}
}

func rollupsToProto(rs []*store.ExerciseRollup) []*traininglogv1.ExerciseRollup {
	out := make([]*traininglogv1.ExerciseRollup, 0, len(rs))
	for _, r := range rs {
		out = append(out, &traininglogv1.ExerciseRollup{
			ExerciseId:           r.ExerciseID,
			ExerciseName:         r.ExerciseName,
			Kind:                 traininglogv1.ExerciseKind(r.Kind),
			SessionsTotal:        r.SessionsTotal,
			SessionsCompleted:    r.SessionsCompleted,
			SessionsSkipped:      r.SessionsSkipped,
			SessionsFailed:       r.SessionsFailed,
			TotalCount:           r.TotalCount,
			TotalDurationSeconds: r.TotalDurationSeconds,
			AvgDifficulty:        r.AvgDifficulty,
		})
	}
	return out
}

// isoWeekRange parses a "YYYY-Www" string and returns the [from, to) UTC range
// covering the corresponding ISO week (Monday 00:00 UTC, exclusive of the next Monday).
func isoWeekRange(s string) (time.Time, time.Time, error) {
	if len(s) != 8 || s[4:6] != "-W" {
		return time.Time{}, time.Time{}, fmt.Errorf("week %q must be YYYY-Www", s)
	}
	year, err := strconv.Atoi(s[0:4])
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("week year: %w", err)
	}
	week, err := strconv.Atoi(s[6:8])
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("week number: %w", err)
	}
	// Find ISO week 1: contains Jan 4. The Monday on/before Jan 4 of the given
	// year is the start of week 1. Week N starts (N-1)*7 days later.
	jan4 := time.Date(year, time.January, 4, 0, 0, 0, 0, time.UTC)
	weekday := int(jan4.Weekday())
	if weekday == 0 {
		weekday = 7 // Make Sunday=7 so Monday=1.
	}
	week1Mon := jan4.AddDate(0, 0, -(weekday - 1))
	from := week1Mon.AddDate(0, 0, (week-1)*7)
	to := from.AddDate(0, 0, 7)
	return from, to, nil
}

// monthRange parses "YYYY-MM" and returns [from, to) UTC range covering that calendar month.
func monthRange(s string) (time.Time, time.Time, error) {
	if len(s) != 7 || s[4] != '-' {
		return time.Time{}, time.Time{}, fmt.Errorf("month %q must be YYYY-MM", s)
	}
	year, err := strconv.Atoi(s[0:4])
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("month year: %w", err)
	}
	mm, err := strconv.Atoi(s[5:7])
	if err != nil || mm < 1 || mm > 12 {
		return time.Time{}, time.Time{}, fmt.Errorf("month month: %v", err)
	}
	from := time.Date(year, time.Month(mm), 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 1, 0)
	return from, to, nil
}

// --- Supplements ---

func (c *TrainingController) ListSupplements(ctx context.Context, req *traininglogv1.ListSupplementsRequest) (*traininglogv1.ListSupplementsResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	sups, err := c.Store.Supplements().List(ctx, uid, req.GetIncludeArchived())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list supplements: %v", err)
	}
	out := make([]*traininglogv1.Supplement, 0, len(sups))
	for _, s := range sups {
		out = append(out, supplementToProto(s))
	}
	return &traininglogv1.ListSupplementsResponse{Supplements: out}, nil
}

func (c *TrainingController) GetSupplement(ctx context.Context, req *traininglogv1.GetSupplementRequest) (*traininglogv1.GetSupplementResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	s, err := c.Store.Supplements().Get(ctx, uid, req.GetId())
	if err != nil {
		return nil, mapStoreErr(err, "supplement")
	}
	return &traininglogv1.GetSupplementResponse{Supplement: supplementToProto(s)}, nil
}

// checkSupplementRoutines validates that every linked routine belongs to the
// user.
func (c *TrainingController) checkSupplementRoutines(ctx context.Context, uid int64, routineIDs []int64) error {
	for _, rid := range routineIDs {
		if _, err := c.Store.Routines().Get(ctx, uid, rid); err != nil {
			return mapStoreErr(err, "routine")
		}
	}
	return nil
}

func (c *TrainingController) CreateSupplement(ctx context.Context, req *traininglogv1.CreateSupplementRequest) (*traininglogv1.CreateSupplementResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	if req.GetDosage() < 0 {
		return nil, status.Error(codes.InvalidArgument, "dosage must be non-negative")
	}
	if err := c.checkSupplementRoutines(ctx, uid, req.GetRoutineIds()); err != nil {
		return nil, err
	}
	days, err := daysFromProto(req.GetDays())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	s := &store.Supplement{
		UserID:            uid,
		Name:              req.GetName(),
		Dosage:            req.GetDosage(),
		Unit:              req.GetUnit(),
		Instructions:      req.GetInstructions(),
		DaysOfWeek:        days,
		Timing:            int32(req.GetTiming()),
		CustomTimingLabel: req.GetCustomTimingLabel(),
		RoutineIDs:        req.GetRoutineIds(),
	}
	if _, err := c.Store.Supplements().Create(ctx, s); err != nil {
		return nil, status.Errorf(codes.Internal, "create supplement: %v", err)
	}
	return &traininglogv1.CreateSupplementResponse{Supplement: supplementToProto(s)}, nil
}

func (c *TrainingController) UpdateSupplement(ctx context.Context, req *traininglogv1.UpdateSupplementRequest) (*traininglogv1.UpdateSupplementResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	if req.GetDosage() < 0 {
		return nil, status.Error(codes.InvalidArgument, "dosage must be non-negative")
	}
	if err := c.checkSupplementRoutines(ctx, uid, req.GetRoutineIds()); err != nil {
		return nil, err
	}
	days, err := daysFromProto(req.GetDays())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	s := &store.Supplement{
		ID:                req.GetId(),
		UserID:            uid,
		Name:              req.GetName(),
		Dosage:            req.GetDosage(),
		Unit:              req.GetUnit(),
		Instructions:      req.GetInstructions(),
		DaysOfWeek:        days,
		Timing:            int32(req.GetTiming()),
		CustomTimingLabel: req.GetCustomTimingLabel(),
		RoutineIDs:        req.GetRoutineIds(),
	}
	if err := c.Store.Supplements().Update(ctx, s); err != nil {
		return nil, mapStoreErr(err, "supplement")
	}
	updated, err := c.Store.Supplements().Get(ctx, uid, s.ID)
	if err != nil {
		return nil, mapStoreErr(err, "supplement")
	}
	return &traininglogv1.UpdateSupplementResponse{Supplement: supplementToProto(updated)}, nil
}

func (c *TrainingController) ArchiveSupplement(ctx context.Context, req *traininglogv1.ArchiveSupplementRequest) (*traininglogv1.ArchiveSupplementResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	if err := c.Store.Supplements().Archive(ctx, uid, req.GetId(), c.Now()); err != nil {
		return nil, mapStoreErr(err, "supplement")
	}
	return &traininglogv1.ArchiveSupplementResponse{}, nil
}

func (c *TrainingController) LogSupplementIntake(ctx context.Context, req *traininglogv1.LogSupplementIntakeRequest) (*traininglogv1.LogSupplementIntakeResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	if req.GetSupplementId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "supplement_id is required")
	}
	switch req.GetStatus() {
	case traininglogv1.IntakeStatus_INTAKE_STATUS_TAKEN,
		traininglogv1.IntakeStatus_INTAKE_STATUS_SKIPPED:
	default:
		return nil, status.Error(codes.InvalidArgument, "status must be INTAKE_STATUS_TAKEN or INTAKE_STATUS_SKIPPED")
	}

	sup, err := c.Store.Supplements().Get(ctx, uid, req.GetSupplementId())
	if err != nil {
		return nil, mapStoreErr(err, "supplement")
	}

	// Server-generated idempotency key when the caller omits one (matches
	// the session-log convention).
	clientID := req.GetClientId()
	if clientID == "" {
		buf := make([]byte, 12)
		if _, err := rand.Read(buf); err != nil {
			return nil, status.Errorf(codes.Internal, "idempotency key: %v", err)
		}
		clientID = "intake-" + hex.EncodeToString(buf)
	}

	dosage := req.GetDosage()
	if dosage == 0 {
		dosage = sup.Dosage // actual dose defaults to the prescribed dose
	}
	takenAt := c.Now()
	if req.TakenAt != nil {
		takenAt = req.GetTakenAt().AsTime()
	}

	intake, err := c.Store.Supplements().LogIntake(ctx, &store.SupplementIntake{
		UserID:       uid,
		SupplementID: sup.ID,
		Status:       int32(req.GetStatus()),
		Dosage:       dosage,
		TakenAt:      takenAt,
		ClientID:     clientID,
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "log intake: %v", err)
	}
	return &traininglogv1.LogSupplementIntakeResponse{Intake: intakeToProto(intake)}, nil
}

func (c *TrainingController) ListSupplementIntakes(ctx context.Context, req *traininglogv1.ListSupplementIntakesRequest) (*traininglogv1.ListSupplementIntakesResponse, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	var from, to time.Time
	if req.From != nil {
		from = req.GetFrom().AsTime()
	}
	if req.To != nil {
		to = req.GetTo().AsTime()
	}
	intakes, err := c.Store.Supplements().ListIntakes(ctx, uid, req.SupplementId,
		orNilTime(&from, req.From != nil), orNilTime(&to, req.To != nil), req.GetLimit())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list intakes: %v", err)
	}
	out := make([]*traininglogv1.SupplementIntake, 0, len(intakes))
	for _, i := range intakes {
		out = append(out, intakeToProto(i))
	}
	return &traininglogv1.ListSupplementIntakesResponse{Intakes: out}, nil
}

// orNilTime hands the store a *time.Time only when the filter was set.
func orNilTime(t *time.Time, set bool) *time.Time {
	if !set {
		return nil
	}
	return t
}

func supplementRollupsToProto(rs []*store.SupplementRollup) []*traininglogv1.SupplementRollup {
	out := make([]*traininglogv1.SupplementRollup, 0, len(rs))
	for _, r := range rs {
		out = append(out, supplementRollupToProto(r))
	}
	return out
}
