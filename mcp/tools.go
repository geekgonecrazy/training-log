package mcp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/geekgonecrazy/training-log/controllers"
	"github.com/geekgonecrazy/training-log/core/auth"
	traininglogv1 "github.com/geekgonecrazy/training-log/models/traininglog/v1"
)

const (
	scopeRead  = "read"
	scopeWrite = "write"
)

// requireScope enforces the read/write scope granted to the caller's token.
func requireScope(ctx context.Context, want string) error {
	claims := auth.AccessTokenClaimsFromContext(ctx)
	if claims == nil {
		return fmt.Errorf("no token claims in context")
	}
	for _, s := range strings.Fields(claims.Scope) {
		if s == want {
			return nil
		}
	}
	return fmt.Errorf("token scope does not include %q", want)
}

func userID(ctx context.Context) (int64, error) {
	return auth.UserIDFromContext(ctx)
}

// --- read tools ---

type listExercisesIn struct {
	IncludeArchived bool `json:"include_archived,omitempty"`
}

func listExercises(h *controllers.TrainingController) mcp.ToolHandlerFor[listExercisesIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listExercisesIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeRead); err != nil {
			return nil, nil, err
		}
		resp, err := h.ListExercises(ctx, &traininglogv1.ListExercisesRequest{IncludeArchived: in.IncludeArchived})
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

type emptyIn struct{}

func listMachines(h *controllers.TrainingController) mcp.ToolHandlerFor[emptyIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeRead); err != nil {
			return nil, nil, err
		}
		resp, err := h.ListMachines(ctx, &traininglogv1.ListMachinesRequest{})
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

type listRoutinesIn struct {
	IncludeArchived bool `json:"include_archived,omitempty"`
}

func listRoutines(h *controllers.TrainingController) mcp.ToolHandlerFor[listRoutinesIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listRoutinesIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeRead); err != nil {
			return nil, nil, err
		}
		resp, err := h.ListRoutines(ctx, &traininglogv1.ListRoutinesRequest{IncludeArchived: in.IncludeArchived})
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

type getRoutineIn struct {
	ID int64 `json:"id"`
}

func getRoutine(h *controllers.TrainingController) mcp.ToolHandlerFor[getRoutineIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in getRoutineIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeRead); err != nil {
			return nil, nil, err
		}
		resp, err := h.GetRoutine(ctx, &traininglogv1.GetRoutineRequest{Id: in.ID})
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

type listSessionsIn struct {
	ExerciseID int64 `json:"exercise_id,omitempty"`
	Limit      int32 `json:"limit,omitempty"`
	// From/To as YYYY-MM-DD, inclusive bounds.
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
}

func listSessions(h *controllers.TrainingController) mcp.ToolHandlerFor[listSessionsIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listSessionsIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeRead); err != nil {
			return nil, nil, err
		}
		req := &traininglogv1.ListSessionsRequest{Limit: in.Limit}
		if in.ExerciseID != 0 {
			req.ExerciseId = &in.ExerciseID
		}
		for raw, dst := range map[string]func(*timestamppb.Timestamp){
			in.From: func(ts *timestamppb.Timestamp) { req.From = ts },
			in.To:   func(ts *timestamppb.Timestamp) { req.To = ts },
		} {
			if raw == "" {
				continue
			}
			t, err := time.Parse("2006-01-02", raw)
			if err != nil {
				return nil, nil, fmt.Errorf("dates must be YYYY-MM-DD: %q", raw)
			}
			dst(timestamppb.New(t))
		}
		resp, err := h.ListSessions(ctx, req)
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

type weeklyReportIn struct {
	// ISO week like "2026-W18"; empty = current week.
	Week string `json:"week,omitempty"`
}

func weeklyReport(h *controllers.TrainingController) mcp.ToolHandlerFor[weeklyReportIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in weeklyReportIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeRead); err != nil {
			return nil, nil, err
		}
		resp, err := h.GetWeeklyReport(ctx, &traininglogv1.GetWeeklyReportRequest{Week: in.Week})
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

type monthlyReportIn struct {
	// YYYY-MM; empty = current month.
	Month string `json:"month,omitempty"`
}

func monthlyReport(h *controllers.TrainingController) mcp.ToolHandlerFor[monthlyReportIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in monthlyReportIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeRead); err != nil {
			return nil, nil, err
		}
		resp, err := h.GetMonthlyReport(ctx, &traininglogv1.GetMonthlyReportRequest{Month: in.Month})
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

func progressionSuggestions(h *controllers.TrainingController) mcp.ToolHandlerFor[emptyIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeRead); err != nil {
			return nil, nil, err
		}
		resp, err := h.ListProgressionSuggestions(ctx, &traininglogv1.ListProgressionSuggestionsRequest{})
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

func registerReadTools(server *mcp.Server, h *controllers.TrainingController) {
	mcp.AddTool(server, &mcp.Tool{Name: "list_exercises",
		Description: "All exercises with their goals (count/duration/sets/weight) and linked machines."}, listExercises(h))
	mcp.AddTool(server, &mcp.Tool{Name: "list_machines",
		Description: "Gym machines with location and notes."}, listMachines(h))
	mcp.AddTool(server, &mcp.Tool{Name: "list_routines",
		Description: "Defined routines (ordered exercise lists)."}, listRoutines(h))
	mcp.AddTool(server, &mcp.Tool{Name: "get_routine",
		Description: "One routine with its ordered exercises."}, getRoutine(h))
	mcp.AddTool(server, &mcp.Tool{Name: "list_sessions",
		Description: "Logged sessions, newest first. Filter by exercise_id and/or date range (YYYY-MM-DD)."}, listSessions(h))
	mcp.AddTool(server, &mcp.Tool{Name: "weekly_report",
		Description: "Per-exercise rollup for an ISO week (e.g. \"2026-W18\"). Empty = current week."}, weeklyReport(h))
	mcp.AddTool(server, &mcp.Tool{Name: "monthly_report",
		Description: "Per-exercise rollup for a month (e.g. \"2026-11\"). Empty = current month."}, monthlyReport(h))
	mcp.AddTool(server, &mcp.Tool{Name: "progression_suggestions",
		Description: "Exercises whose recent performance suggests a goal bump."}, progressionSuggestions(h))
}

// --- write tools ---

type logSessionIn struct {
	ExerciseID      int64  `json:"exercise_id"`
	CountCompleted  *int32 `json:"count_completed,omitempty"`
	DurationSeconds *int32 `json:"duration_seconds,omitempty"`
	// Difficulty 1 (easy) to 5 (failure) per the Difficulty enum.
	Difficulty *int32   `json:"difficulty,omitempty"`
	WeightLb   *float64 `json:"weight_lb,omitempty"`
	SetIndex   *int32   `json:"set_index,omitempty"`
	SetTotal   *int32   `json:"set_total,omitempty"`
	// Perceived effort 1-10 and reps in reserve.
	RPE *int32 `json:"rpe,omitempty"`
	RIR *int32 `json:"rir,omitempty"`
	// Run/walk data (meters / seconds).
	DistanceMeters     *int32 `json:"distance_meters,omitempty"`
	RunDistanceMeters  *int32 `json:"run_distance_meters,omitempty"`
	RunDurationSeconds *int32 `json:"run_duration_seconds,omitempty"`
	LongestRunSeconds  *int32 `json:"longest_run_seconds,omitempty"`
	AvgHeartRate       *int32 `json:"avg_heart_rate,omitempty"`
	MaxHeartRate       *int32 `json:"max_heart_rate,omitempty"`
	Notes              string `json:"notes,omitempty"`
	// RFC 3339 timestamp; empty = now.
	StartedAt string `json:"started_at,omitempty"`
	// Optional idempotency key; a stable one is generated if omitted.
	ClientID string `json:"client_id,omitempty"`
}

func logSession(h *controllers.TrainingController) mcp.ToolHandlerFor[logSessionIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in logSessionIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeWrite); err != nil {
			return nil, nil, err
		}
		if in.ExerciseID <= 0 {
			return nil, nil, fmt.Errorf("exercise_id is required")
		}
		clientID := in.ClientID
		if clientID == "" {
			buf := make([]byte, 12)
			if _, err := rand.Read(buf); err != nil {
				return nil, nil, fmt.Errorf("idempotency key: %w", err)
			}
			clientID = "mcp-" + hex.EncodeToString(buf)
		}
		started := time.Now()
		if in.StartedAt != "" {
			t, err := time.Parse(time.RFC3339, in.StartedAt)
			if err != nil {
				return nil, nil, fmt.Errorf("started_at must be RFC 3339: %w", err)
			}
			started = t
		}
		r := &traininglogv1.LogSessionRequest{
			ClientId:           clientID,
			ExerciseId:         in.ExerciseID,
			StartedAt:          timestamppb.New(started),
			Notes:              in.Notes,
			CountCompleted:     in.CountCompleted,
			DurationSeconds:    in.DurationSeconds,
			WeightLb:           in.WeightLb,
			SetIndex:           in.SetIndex,
			SetTotal:           in.SetTotal,
			Rpe:                in.RPE,
			Rir:                in.RIR,
			DistanceMeters:     in.DistanceMeters,
			RunDistanceMeters:  in.RunDistanceMeters,
			RunDurationSeconds: in.RunDurationSeconds,
			LongestRunSeconds:  in.LongestRunSeconds,
			AvgHeartRate:       in.AvgHeartRate,
			MaxHeartRate:       in.MaxHeartRate,
		}
		if in.Difficulty != nil {
			d := traininglogv1.Difficulty(*in.Difficulty)
			r.Difficulty = &d
		}
		resp, err := h.LogSession(ctx, r)
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

type startRoutineIn struct {
	RoutineID int64 `json:"routine_id"`
}

func startRoutine(h *controllers.TrainingController) mcp.ToolHandlerFor[startRoutineIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in startRoutineIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeWrite); err != nil {
			return nil, nil, err
		}
		resp, err := h.StartRoutine(ctx, &traininglogv1.StartRoutineRequest{RoutineId: in.RoutineID})
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

type checkpointRunIn struct {
	RunID int64 `json:"run_id"`
	// The runner state snapshot, matching RoutineRunCheckpoint:
	// {"cursor":0,"phase":"running","items":[{"sets_done":1,"total_sets":3}]}
	Checkpoint string `json:"checkpoint"`
}

func checkpointRun(h *controllers.TrainingController) mcp.ToolHandlerFor[checkpointRunIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in checkpointRunIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeWrite); err != nil {
			return nil, nil, err
		}
		cp := &traininglogv1.RoutineRunCheckpoint{}
		if err := json.Unmarshal([]byte(in.Checkpoint), cp); err != nil {
			return nil, nil, fmt.Errorf("checkpoint must be a RoutineRunCheckpoint JSON object: %w", err)
		}
		resp, err := h.CheckpointRun(ctx, &traininglogv1.CheckpointRunRequest{RunId: in.RunID, Checkpoint: cp})
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

type endRunIn struct {
	RunID int64 `json:"run_id"`
	// Overall perceived effort for the whole routine, 1-10; optional.
	OverallRPE *int32 `json:"overall_rpe,omitempty"`
}

func endRun(h *controllers.TrainingController) mcp.ToolHandlerFor[endRunIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in endRunIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeWrite); err != nil {
			return nil, nil, err
		}
		resp, err := h.EndRoutineRun(ctx, &traininglogv1.EndRoutineRunRequest{RunId: in.RunID, OverallRpe: in.OverallRPE})
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

func registerWriteTools(server *mcp.Server, h *controllers.TrainingController) {
	mcp.AddTool(server, &mcp.Tool{Name: "log_session",
		Description: "Log a completed set/workout for an exercise. Exactly one of count_completed or duration_seconds usually applies; difficulty 1-5; optional rpe 1-10 (10 = max effort) and rir (reps in reserve); run exercises take distance_meters, run_distance_meters, run_duration_seconds, longest_run_seconds, avg/max_heart_rate."}, logSession(h))
	mcp.AddTool(server, &mcp.Tool{Name: "start_routine",
		Description: "Start a routine run; returns the run ID and its items."}, startRoutine(h))
	mcp.AddTool(server, &mcp.Tool{Name: "checkpoint_run",
		Description: "Snapshot an in-progress routine run so it can be resumed (crash safety)."}, checkpointRun(h))
	mcp.AddTool(server, &mcp.Tool{Name: "end_run",
		Description: "Finish a routine run, optionally rating the overall effort (rpe 1-10)."}, endRun(h))
}

// --- runs ---

func getActiveRun(h *controllers.TrainingController) mcp.ToolHandlerFor[emptyIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeRead); err != nil {
			return nil, nil, err
		}
		resp, err := h.ListActiveRuns(ctx, &traininglogv1.ListActiveRunsRequest{})
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

// --- exercise start/end ---

type startExerciseIn struct {
	ExerciseID int64 `json:"exercise_id"`
	// Optional: attach the session to a routine run.
	RoutineRunID int64    `json:"routine_run_id,omitempty"`
	WeightLb     *float64 `json:"weight_lb,omitempty"`
	SetIndex     *int32   `json:"set_index,omitempty"`
	SetTotal     *int32   `json:"set_total,omitempty"`
}

func startExercise(h *controllers.TrainingController) mcp.ToolHandlerFor[startExerciseIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in startExerciseIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeWrite); err != nil {
			return nil, nil, err
		}
		if in.ExerciseID <= 0 {
			return nil, nil, fmt.Errorf("exercise_id is required")
		}
		buf := make([]byte, 12)
		if _, err := rand.Read(buf); err != nil {
			return nil, nil, err
		}
		r := &traininglogv1.LogSessionRequest{
			ClientId:   "mcp-" + hex.EncodeToString(buf),
			ExerciseId: in.ExerciseID,
			StartedAt:  timestamppb.New(time.Now()),
			Status:     traininglogv1.SessionStatus_SESSION_STATUS_IN_PROGRESS,
			WeightLb:   in.WeightLb,
			SetIndex:   in.SetIndex,
			SetTotal:   in.SetTotal,
		}
		if in.RoutineRunID > 0 {
			r.RoutineRunId = &in.RoutineRunID
		}
		resp, err := h.LogSession(ctx, r)
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

type endExerciseIn struct {
	SessionID int64 `json:"session_id"`
	// Final results; everything optional so partial progress can be recorded.
	CountCompleted  *int32 `json:"count_completed,omitempty"`
	DurationSeconds *int32 `json:"duration_seconds,omitempty"`
	// Difficulty 1 (easy) to 5 (failure).
	Difficulty *int32   `json:"difficulty,omitempty"`
	WeightLb   *float64 `json:"weight_lb,omitempty"`
	Notes      string   `json:"notes,omitempty"`
	// Perceived effort 1-10 and reps in reserve.
	RPE *int32 `json:"rpe,omitempty"`
	RIR *int32 `json:"rir,omitempty"`
	// Run/walk data (meters / seconds).
	DistanceMeters     *int32 `json:"distance_meters,omitempty"`
	RunDistanceMeters  *int32 `json:"run_distance_meters,omitempty"`
	RunDurationSeconds *int32 `json:"run_duration_seconds,omitempty"`
	LongestRunSeconds  *int32 `json:"longest_run_seconds,omitempty"`
	AvgHeartRate       *int32 `json:"avg_heart_rate,omitempty"`
	MaxHeartRate       *int32 `json:"max_heart_rate,omitempty"`
	// Mark FAILED instead of COMPLETED (e.g. gave up mid-set).
	Failed bool `json:"failed,omitempty"`
}

func endExercise(h *controllers.TrainingController) mcp.ToolHandlerFor[endExerciseIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in endExerciseIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeWrite); err != nil {
			return nil, nil, err
		}
		if in.SessionID <= 0 {
			return nil, nil, fmt.Errorf("session_id is required")
		}
		status := traininglogv1.SessionStatus_SESSION_STATUS_COMPLETED
		if in.Failed {
			status = traininglogv1.SessionStatus_SESSION_STATUS_FAILED
		}
		r := &traininglogv1.UpdateSessionRequest{
			Id:                 in.SessionID,
			Status:             &status,
			CountCompleted:     in.CountCompleted,
			DurationSeconds:    in.DurationSeconds,
			Notes:              &in.Notes,
			WeightLb:           in.WeightLb,
			EndedAt:            timestamppb.New(time.Now()),
			Rpe:                in.RPE,
			Rir:                in.RIR,
			DistanceMeters:     in.DistanceMeters,
			RunDistanceMeters:  in.RunDistanceMeters,
			RunDurationSeconds: in.RunDurationSeconds,
			LongestRunSeconds:  in.LongestRunSeconds,
			AvgHeartRate:       in.AvgHeartRate,
			MaxHeartRate:       in.MaxHeartRate,
		}
		if in.Difficulty != nil {
			d := traininglogv1.Difficulty(*in.Difficulty)
			r.Difficulty = &d
		}
		resp, err := h.UpdateSession(ctx, r)
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

// --- exercise / machine / routine CRUD ---

var exerciseKinds = traininglogv1.ExerciseKind_value

func kindFromString(s string) (traininglogv1.ExerciseKind, error) {
	v, ok := exerciseKinds[s]
	if !ok {
		return 0, fmt.Errorf("kind must be one of: EXERCISE_KIND_TIMED, EXERCISE_KIND_COUNTED, EXERCISE_KIND_LOGGED, EXERCISE_KIND_WEIGHTED, EXERCISE_KIND_RUN")
	}
	return traininglogv1.ExerciseKind(v), nil
}

type createExerciseIn struct {
	Name                string   `json:"name"`
	Kind                string   `json:"kind"`
	MachineID           *int64   `json:"machine_id,omitempty"`
	GoalCount           *int32   `json:"goal_count,omitempty"`
	GoalDurationSeconds *int32   `json:"goal_duration_seconds,omitempty"`
	GoalSets            *int32   `json:"goal_sets,omitempty"`
	GoalWeightLb        *float64 `json:"goal_weight_lb,omitempty"`
	GoalDistanceMeters  *int32   `json:"goal_distance_meters,omitempty"`
	Instructions        string   `json:"instructions,omitempty"`
}

func createExercise(h *controllers.TrainingController) mcp.ToolHandlerFor[createExerciseIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in createExerciseIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeWrite); err != nil {
			return nil, nil, err
		}
		kind, err := kindFromString(in.Kind)
		if err != nil {
			return nil, nil, err
		}
		resp, err := h.CreateExercise(ctx, &traininglogv1.CreateExerciseRequest{
			Name: in.Name, Kind: kind,
			MachineId: in.MachineID, GoalCount: in.GoalCount,
			GoalDurationSeconds: in.GoalDurationSeconds, Instructions: in.Instructions,
			GoalSets: in.GoalSets, GoalWeightLb: in.GoalWeightLb,
			GoalDistanceMeters: in.GoalDistanceMeters,
		})
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

type updateExerciseIn struct {
	ID                  int64    `json:"id"`
	Name                string   `json:"name"`
	Kind                string   `json:"kind"`
	MachineID           *int64   `json:"machine_id,omitempty"`
	GoalCount           *int32   `json:"goal_count,omitempty"`
	GoalDurationSeconds *int32   `json:"goal_duration_seconds,omitempty"`
	GoalSets            *int32   `json:"goal_sets,omitempty"`
	GoalWeightLb        *float64 `json:"goal_weight_lb,omitempty"`
	GoalDistanceMeters  *int32   `json:"goal_distance_meters,omitempty"`
	Instructions        string   `json:"instructions,omitempty"`
	// Clear the machine link (exercise is bodyweight/no equipment).
	ClearMachine bool `json:"clear_machine,omitempty"`
}

func updateExercise(h *controllers.TrainingController) mcp.ToolHandlerFor[updateExerciseIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in updateExerciseIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeWrite); err != nil {
			return nil, nil, err
		}
		kind, err := kindFromString(in.Kind)
		if err != nil {
			return nil, nil, err
		}
		if in.ClearMachine {
			zero := int64(0)
			in.MachineID = &zero
		}
		resp, err := h.UpdateExercise(ctx, &traininglogv1.UpdateExerciseRequest{
			Id: in.ID, Name: in.Name, Kind: kind,
			MachineId: in.MachineID, GoalCount: in.GoalCount,
			GoalDurationSeconds: in.GoalDurationSeconds, Instructions: in.Instructions,
			GoalSets: in.GoalSets, GoalWeightLb: in.GoalWeightLb,
			GoalDistanceMeters: in.GoalDistanceMeters,
		})
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

type archiveIn struct {
	ID int64 `json:"id"`
}

func archiveExercise(h *controllers.TrainingController) mcp.ToolHandlerFor[archiveIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in archiveIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeWrite); err != nil {
			return nil, nil, err
		}
		if _, err := h.ArchiveExercise(ctx, &traininglogv1.ArchiveExerciseRequest{Id: in.ID}); err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "archived"}}}, nil, nil
	}
}

type createMachineIn struct {
	Name     string `json:"name"`
	Location string `json:"location,omitempty"`
	Notes    string `json:"notes,omitempty"`
}

func createMachine(h *controllers.TrainingController) mcp.ToolHandlerFor[createMachineIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in createMachineIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeWrite); err != nil {
			return nil, nil, err
		}
		resp, err := h.CreateMachine(ctx, &traininglogv1.CreateMachineRequest{Name: in.Name, Location: in.Location, Notes: in.Notes})
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

type updateMachineIn struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Location string `json:"location,omitempty"`
	Notes    string `json:"notes,omitempty"`
}

func updateMachine(h *controllers.TrainingController) mcp.ToolHandlerFor[updateMachineIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in updateMachineIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeWrite); err != nil {
			return nil, nil, err
		}
		resp, err := h.UpdateMachine(ctx, &traininglogv1.UpdateMachineRequest{Id: in.ID, Name: in.Name, Location: in.Location, Notes: in.Notes})
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

type createRoutineIn struct {
	Name string `json:"name"`
	// Ordered exercise IDs — the run executes them in this order.
	ExerciseIDs   []int64 `json:"exercise_ids"`
	AlternateSets bool    `json:"alternate_sets,omitempty"`
	// Optional weekly schedule, e.g. ["monday", "wednesday"].
	Days []string `json:"days,omitempty"`
}

func createRoutine(h *controllers.TrainingController) mcp.ToolHandlerFor[createRoutineIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in createRoutineIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeWrite); err != nil {
			return nil, nil, err
		}
		if len(in.ExerciseIDs) == 0 {
			return nil, nil, fmt.Errorf("exercise_ids is required")
		}
		days, err := parseDays(in.Days)
		if err != nil {
			return nil, nil, err
		}
		resp, err := h.CreateRoutine(ctx, &traininglogv1.CreateRoutineRequest{
			Name: in.Name, ExerciseIds: in.ExerciseIDs, AlternateSets: in.AlternateSets, Days: days,
		})
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

type updateRoutineIn struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// If non-empty, replaces the ordered item set; omit to keep current items.
	ExerciseIDs   []int64 `json:"exercise_ids,omitempty"`
	AlternateSets bool    `json:"alternate_sets,omitempty"`
	// Replaces the weekly schedule, e.g. ["tuesday", "friday"]; omit/empty to clear.
	Days []string `json:"days,omitempty"`
}

func updateRoutine(h *controllers.TrainingController) mcp.ToolHandlerFor[updateRoutineIn, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in updateRoutineIn) (*mcp.CallToolResult, any, error) {
		if err := requireScope(ctx, scopeWrite); err != nil {
			return nil, nil, err
		}
		days, err := parseDays(in.Days)
		if err != nil {
			return nil, nil, err
		}
		resp, err := h.UpdateRoutine(ctx, &traininglogv1.UpdateRoutineRequest{
			Id: in.ID, Name: in.Name, ExerciseIds: in.ExerciseIDs, AlternateSets: in.AlternateSets, Days: days,
		})
		if err != nil {
			return nil, nil, err
		}
		return protoText(resp)
	}
}

// --- registration ---

// parseDays converts day names ("monday", "TUESDAY", ...) to proto enums.
var dayNames = map[string]traininglogv1.DayOfWeek{
	"MONDAY":    traininglogv1.DayOfWeek_DAY_OF_WEEK_MONDAY,
	"TUESDAY":   traininglogv1.DayOfWeek_DAY_OF_WEEK_TUESDAY,
	"WEDNESDAY": traininglogv1.DayOfWeek_DAY_OF_WEEK_WEDNESDAY,
	"THURSDAY":  traininglogv1.DayOfWeek_DAY_OF_WEEK_THURSDAY,
	"FRIDAY":    traininglogv1.DayOfWeek_DAY_OF_WEEK_FRIDAY,
	"SATURDAY":  traininglogv1.DayOfWeek_DAY_OF_WEEK_SATURDAY,
	"SUNDAY":    traininglogv1.DayOfWeek_DAY_OF_WEEK_SUNDAY,
}

func parseDays(raw []string) ([]traininglogv1.DayOfWeek, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	out := make([]traininglogv1.DayOfWeek, 0, len(raw))
	for _, s := range raw {
		d, ok := dayNames[strings.ToUpper(strings.TrimSpace(s))]
		if !ok {
			return nil, fmt.Errorf("invalid day %q: use monday, tuesday, wednesday, thursday, friday, saturday or sunday", s)
		}
		out = append(out, d)
	}
	return out, nil
}

func registerRunAndCrudTools(server *mcp.Server, h *controllers.TrainingController) {
	mcp.AddTool(server, &mcp.Tool{Name: "get_active_run",
		Description: "In-progress routine run(s), if any, with their routine names and checkpoint state."}, getActiveRun(h))
	mcp.AddTool(server, &mcp.Tool{Name: "start_exercise",
		Description: "Begin an individual exercise set: creates an in-progress session. Pair with end_exercise."}, startExercise(h))
	mcp.AddTool(server, &mcp.Tool{Name: "end_exercise",
		Description: "Finish an in-progress session: sets the final status, ended time and results (plus optional rpe 1-10, rir, and run data for run exercises)."}, endExercise(h))
	mcp.AddTool(server, &mcp.Tool{Name: "create_exercise",
		Description: "Create an exercise (kind: EXERCISE_KIND_TIMED, EXERCISE_KIND_COUNTED, EXERCISE_KIND_LOGGED, EXERCISE_KIND_WEIGHTED or EXERCISE_KIND_RUN with matching goal fields — RUN takes goal_distance_meters and/or goal_duration_seconds)."}, createExercise(h))
	mcp.AddTool(server, &mcp.Tool{Name: "update_exercise",
		Description: "Edit an exercise's name, kind, machine link or goals."}, updateExercise(h))
	mcp.AddTool(server, &mcp.Tool{Name: "archive_exercise",
		Description: "Archive (soft-delete) an exercise."}, archiveExercise(h))
	mcp.AddTool(server, &mcp.Tool{Name: "create_machine",
		Description: "Register a gym machine."}, createMachine(h))
	mcp.AddTool(server, &mcp.Tool{Name: "update_machine",
		Description: "Edit a machine's name, location or notes."}, updateMachine(h))
	mcp.AddTool(server, &mcp.Tool{Name: "create_routine",
		Description: "Create a routine from an ordered list of exercise IDs, optionally scheduled on days of the week."}, createRoutine(h))
	mcp.AddTool(server, &mcp.Tool{Name: "update_routine",
		Description: "Rename a routine, reorder/replace its exercises, toggle alternate-sets, or set its scheduled days."}, updateRoutine(h))
}
