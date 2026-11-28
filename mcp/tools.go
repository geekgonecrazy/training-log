package mcp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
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

func registerReadTools(server *mcp.Server, h *controllers.TrainingController) {
	addProtoTool(server, "list_exercises",
		"All exercises with their goals (count/duration/sets/weight) and linked machines.",
		&traininglogv1.ListExercisesRequest{}, nil, nil,
		func(ctx context.Context, req *traininglogv1.ListExercisesRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeRead); err != nil {
				return nil, err
			}
			resp, err := h.ListExercises(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "get_exercise",
		"One exercise with its goals and linked machine.",
		&traininglogv1.GetExerciseRequest{}, []string{"id"}, nil,
		func(ctx context.Context, req *traininglogv1.GetExerciseRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeRead); err != nil {
				return nil, err
			}
			resp, err := h.GetExercise(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "list_machines",
		"Gym machines with location and notes.",
		&traininglogv1.ListMachinesRequest{}, nil, nil,
		func(ctx context.Context, req *traininglogv1.ListMachinesRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeRead); err != nil {
				return nil, err
			}
			resp, err := h.ListMachines(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "get_machine",
		"One gym machine.",
		&traininglogv1.GetMachineRequest{}, []string{"id"}, nil,
		func(ctx context.Context, req *traininglogv1.GetMachineRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeRead); err != nil {
				return nil, err
			}
			resp, err := h.GetMachine(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "list_routines",
		"Defined routines (ordered exercise lists).",
		&traininglogv1.ListRoutinesRequest{}, nil, nil,
		func(ctx context.Context, req *traininglogv1.ListRoutinesRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeRead); err != nil {
				return nil, err
			}
			resp, err := h.ListRoutines(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "get_routine",
		"One routine with its ordered exercises.",
		&traininglogv1.GetRoutineRequest{}, []string{"id"}, nil,
		func(ctx context.Context, req *traininglogv1.GetRoutineRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeRead); err != nil {
				return nil, err
			}
			resp, err := h.GetRoutine(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	// Dates: protojson wants full RFC 3339, but YYYY-MM-DD is friendlier for
	// an LLM — expand date-only values to midnight boundaries before parsing.
	expandDateArgs := func(args map[string]any) {
		for _, key := range []string{"from", "to"} {
			if s, ok := args[key].(string); ok && len(s) == 10 && s[4] == '-' {
				if t, err := time.Parse("2006-01-02", s); err == nil {
					if key == "to" {
						t = t.Add(24 * time.Hour) // `to` is exclusive
					}
					args[key] = t.Format(time.RFC3339)
				}
			}
		}
	}

	addProtoTool(server, "list_sessions",
		"Logged sessions, newest first. Filter by exercise_id and/or date range (YYYY-MM-DD or RFC 3339).",
		&traininglogv1.ListSessionsRequest{}, nil, expandDateArgs,
		func(ctx context.Context, req *traininglogv1.ListSessionsRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeRead); err != nil {
				return nil, err
			}
			resp, err := h.ListSessions(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "weekly_report",
		`Per-exercise rollup for an ISO week (e.g. "2026-W18"). Empty = current week.`,
		&traininglogv1.GetWeeklyReportRequest{}, nil, nil,
		func(ctx context.Context, req *traininglogv1.GetWeeklyReportRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeRead); err != nil {
				return nil, err
			}
			resp, err := h.GetWeeklyReport(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "monthly_report",
		`Per-exercise rollup for a month (e.g. "2026-11"). Empty = current month.`,
		&traininglogv1.GetMonthlyReportRequest{}, nil, nil,
		func(ctx context.Context, req *traininglogv1.GetMonthlyReportRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeRead); err != nil {
				return nil, err
			}
			resp, err := h.GetMonthlyReport(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "progression_suggestions",
		"Exercises whose recent performance suggests a goal bump.",
		&traininglogv1.ListProgressionSuggestionsRequest{}, nil, nil,
		func(ctx context.Context, req *traininglogv1.ListProgressionSuggestionsRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeRead); err != nil {
				return nil, err
			}
			resp, err := h.ListProgressionSuggestions(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})
}

// --- write tools ---

func registerWriteTools(server *mcp.Server, h *controllers.TrainingController) {
	// log_session: default client_id (idempotency) + started_at (now) when
	// the caller leaves them out.
	addProtoTool(server, "log_session",
		"Log a completed set/workout for an exercise. Exactly one of count_completed or duration_seconds usually applies; difficulty is a DIFFICULTY_* enum name; optional rpe 1-10 (10 = max effort), rir (reps in reserve); run exercises take distance_meters, run_distance_meters, run_duration_seconds, longest_run_seconds, avg/max_heart_rate.",
		&traininglogv1.LogSessionRequest{}, []string{"exerciseId"}, nil,
		func(ctx context.Context, req *traininglogv1.LogSessionRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeWrite); err != nil {
				return nil, err
			}
			if req.GetExerciseId() <= 0 {
				return nil, fmt.Errorf("exercise_id is required")
			}
			if req.GetClientId() == "" {
				buf := make([]byte, 12)
				if _, err := rand.Read(buf); err != nil {
					return nil, fmt.Errorf("idempotency key: %w", err)
				}
				req.ClientId = "mcp-" + hex.EncodeToString(buf)
			}
			if req.GetStartedAt() == nil {
				req.StartedAt = timestamppb.New(time.Now())
			}
			resp, err := h.LogSession(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "start_routine",
		"Start a routine run; returns the run ID and its items.",
		&traininglogv1.StartRoutineRequest{}, []string{"routineId"}, nil,
		func(ctx context.Context, req *traininglogv1.StartRoutineRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeWrite); err != nil {
				return nil, err
			}
			resp, err := h.StartRoutine(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "checkpoint_run",
		"Snapshot an in-progress routine run so it can be resumed (crash safety): a RoutineRunCheckpoint object.",
		&traininglogv1.CheckpointRunRequest{}, []string{"runId", "checkpoint"}, nil,
		func(ctx context.Context, req *traininglogv1.CheckpointRunRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeWrite); err != nil {
				return nil, err
			}
			resp, err := h.CheckpointRun(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "end_run",
		"Finish a routine run, optionally rating the overall effort (rpe 1-10).",
		&traininglogv1.EndRoutineRunRequest{}, []string{"runId"}, nil,
		func(ctx context.Context, req *traininglogv1.EndRoutineRunRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeWrite); err != nil {
				return nil, err
			}
			resp, err := h.EndRoutineRun(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})
}

// --- runs ---

func getActiveRun(h *controllers.TrainingController) protoHandler[*traininglogv1.ListActiveRunsRequest] {
	return func(ctx context.Context, req *traininglogv1.ListActiveRunsRequest) (*mcp.CallToolResult, error) {
		if err := requireScope(ctx, scopeRead); err != nil {
			return nil, err
		}
		resp, err := h.ListActiveRuns(ctx, req)
		if err != nil {
			return nil, err
		}
		return protoText(resp)
	}
}

// --- exercise start/end ---

func registerRunAndCrudTools(server *mcp.Server, h *controllers.TrainingController) {
	// start_exercise: defaults client_id, started_at and the IN_PROGRESS
	// status; everything else comes from the request as-is.
	addProtoTool(server, "start_exercise",
		"Begin an individual exercise set: creates an in-progress session. Pair with end_exercise.",
		&traininglogv1.LogSessionRequest{}, []string{"exerciseId"}, nil,
		func(ctx context.Context, req *traininglogv1.LogSessionRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeWrite); err != nil {
				return nil, err
			}
			if req.GetExerciseId() <= 0 {
				return nil, fmt.Errorf("exercise_id is required")
			}
			if req.GetClientId() == "" {
				buf := make([]byte, 12)
				if _, err := rand.Read(buf); err != nil {
					return nil, fmt.Errorf("idempotency key: %w", err)
				}
				req.ClientId = "mcp-" + hex.EncodeToString(buf)
			}
			if req.GetStartedAt() == nil {
				req.StartedAt = timestamppb.New(time.Now())
			}
			if req.GetStatus() == traininglogv1.SessionStatus_SESSION_STATUS_UNSPECIFIED {
				req.Status = traininglogv1.SessionStatus_SESSION_STATUS_IN_PROGRESS
			}
			resp, err := h.LogSession(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	// end_exercise: defaults ended_at + COMPLETED status.
	addProtoTool(server, "end_exercise",
		"Finish an in-progress session: sets the final status (SESSION_STATUS_COMPLETED or SESSION_STATUS_FAILED), ended time and results (optional rpe 1-10, rir, and run data for run exercises).",
		&traininglogv1.UpdateSessionRequest{}, []string{"id"}, nil,
		func(ctx context.Context, req *traininglogv1.UpdateSessionRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeWrite); err != nil {
				return nil, err
			}
			if req.GetId() <= 0 {
				return nil, fmt.Errorf("session_id is required")
			}
			if req.GetEndedAt() == nil {
				req.EndedAt = timestamppb.New(time.Now())
			}
			if req.GetStatus() == traininglogv1.SessionStatus_SESSION_STATUS_UNSPECIFIED {
				completed := traininglogv1.SessionStatus_SESSION_STATUS_COMPLETED
				req.Status = &completed
			}
			resp, err := h.UpdateSession(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	// --- exercise / machine / routine CRUD ---

	addProtoTool(server, "create_exercise",
		"Create an exercise. kind is an EXERCISE_KIND_* enum name (TIMED/COUNTED/LOGGED/WEIGHTED/RUN) with matching goal fields — RUN takes goal_distance_meters and/or goal_duration_seconds.",
		&traininglogv1.CreateExerciseRequest{}, []string{"name", "kind"}, nil,
		func(ctx context.Context, req *traininglogv1.CreateExerciseRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeWrite); err != nil {
				return nil, err
			}
			resp, err := h.CreateExercise(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "update_exercise",
		"Edit an exercise's name, kind, machine link or goals. To clear the machine link, set machine_id to 0.",
		&traininglogv1.UpdateExerciseRequest{}, []string{"id", "name", "kind"}, nil,
		func(ctx context.Context, req *traininglogv1.UpdateExerciseRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeWrite); err != nil {
				return nil, err
			}
			resp, err := h.UpdateExercise(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "archive_exercise",
		"Archive (soft-delete) an exercise.",
		&traininglogv1.ArchiveExerciseRequest{}, []string{"id"}, nil,
		func(ctx context.Context, req *traininglogv1.ArchiveExerciseRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeWrite); err != nil {
				return nil, err
			}
			resp, err := h.ArchiveExercise(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "create_machine",
		"Register a gym machine.",
		&traininglogv1.CreateMachineRequest{}, []string{"name"}, nil,
		func(ctx context.Context, req *traininglogv1.CreateMachineRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeWrite); err != nil {
				return nil, err
			}
			resp, err := h.CreateMachine(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "update_machine",
		"Edit a machine's name, location or notes.",
		&traininglogv1.UpdateMachineRequest{}, []string{"id", "name"}, nil,
		func(ctx context.Context, req *traininglogv1.UpdateMachineRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeWrite); err != nil {
				return nil, err
			}
			resp, err := h.UpdateMachine(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "create_routine",
		"Create a routine from an ordered list of exercise IDs, optionally scheduled on days of the week.",
		&traininglogv1.CreateRoutineRequest{}, []string{"name", "exerciseIds"}, nil,
		func(ctx context.Context, req *traininglogv1.CreateRoutineRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeWrite); err != nil {
				return nil, err
			}
			resp, err := h.CreateRoutine(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "update_routine",
		"Rename a routine, reorder/replace its exercises, toggle alternate-sets, or set its scheduled days.",
		&traininglogv1.UpdateRoutineRequest{}, []string{"id", "name"}, nil,
		func(ctx context.Context, req *traininglogv1.UpdateRoutineRequest) (*mcp.CallToolResult, error) {
			if err := requireScope(ctx, scopeWrite); err != nil {
				return nil, err
			}
			resp, err := h.UpdateRoutine(ctx, req)
			if err != nil {
				return nil, err
			}
			return protoText(resp)
		})

	addProtoTool(server, "get_active_run",
		"In-progress routine run(s), if any, with their routine names and checkpoint state.",
		&traininglogv1.ListActiveRunsRequest{}, nil, nil,
		getActiveRun(h))
}
