package mcp

// Alignment guard: the MCP surface is GENERATED from the proto requests
// (see proto_tools.go), so it cannot drift from the API by construction.
// This test keeps it honest:
//
//   - every tool that should exist is registered, and no tool exists that
//     isn't in the expected set;
//   - each tool's served input schema is byte-identical to the schema derived
//     from its proto request — catching anyone replacing the generated
//     schema with a hand-written one.

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/geekgonecrazy/training-log/controllers"
	traininglogv1 "github.com/geekgonecrazy/training-log/models/traininglog/v1"
	"google.golang.org/protobuf/proto"
)

// expectedTools maps every registered tool to the proto request it forwards
// to. Adding a tool without a contract (or dropping one) fails the test.
var expectedTools = map[string]proto.Message{
	"list_machines":           &traininglogv1.ListMachinesRequest{},
	"get_machine":             &traininglogv1.GetMachineRequest{},
	"create_machine":          &traininglogv1.CreateMachineRequest{},
	"update_machine":          &traininglogv1.UpdateMachineRequest{},
	"list_exercises":          &traininglogv1.ListExercisesRequest{},
	"get_exercise":            &traininglogv1.GetExerciseRequest{},
	"create_exercise":         &traininglogv1.CreateExerciseRequest{},
	"update_exercise":         &traininglogv1.UpdateExerciseRequest{},
	"archive_exercise":        &traininglogv1.ArchiveExerciseRequest{},
	"list_routines":           &traininglogv1.ListRoutinesRequest{},
	"get_routine":             &traininglogv1.GetRoutineRequest{},
	"create_routine":          &traininglogv1.CreateRoutineRequest{},
	"update_routine":          &traininglogv1.UpdateRoutineRequest{},
	"list_sessions":           &traininglogv1.ListSessionsRequest{},
	"weekly_report":           &traininglogv1.GetWeeklyReportRequest{},
	"monthly_report":          &traininglogv1.GetMonthlyReportRequest{},
	"progression_suggestions": &traininglogv1.ListProgressionSuggestionsRequest{},
	"log_session":             &traininglogv1.LogSessionRequest{},
	"start_routine":           &traininglogv1.StartRoutineRequest{},
	"checkpoint_run":          &traininglogv1.CheckpointRunRequest{},
	"end_run":                 &traininglogv1.EndRoutineRunRequest{},
	"get_active_run":          &traininglogv1.ListActiveRunsRequest{},
	"start_exercise":          &traininglogv1.LogSessionRequest{},
	"end_exercise":            &traininglogv1.UpdateSessionRequest{},
}

func TestMCPToolsAlignWithProtos(t *testing.T) {
	ctx := context.Background()

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	srv := New(controllers.NewTrainingController(nil), slog.New(slog.DiscardHandler))
	if _, err := srv.Connect(ctx, serverTransport, nil); err != nil {
		t.Fatalf("connect server: %v", err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "alignment-test", Version: "0"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("connect client: %v", err)
	}
	defer session.Close()

	res, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}

	registered := map[string]*mcp.Tool{}
	for _, tool := range res.Tools {
		registered[tool.Name] = tool
	}

	for name := range expectedTools {
		if _, ok := registered[name]; !ok {
			t.Errorf("tool %q is expected but not registered on the server", name)
		}
	}
	for name := range registered {
		if _, ok := expectedTools[name]; !ok {
			t.Errorf("tool %q is registered but not in expectedTools — add it", name)
		}
	}

	for name := range expectedTools {
		tool := registered[name]
		if tool == nil {
			continue
		}
		// The served schema must be exactly the one generated from the proto
		// descriptor at registration. Hand-editing a schema would reintroduce
		// the drift this file exists to prevent. Compared as JSON because the
		// in-memory transport round-trips the schema through JSON (turning
		// []string into []any etc.).
		gotJSON, err := json.Marshal(tool.InputSchema)
		if err != nil {
			t.Fatalf("marshal served schema for %q: %v", name, err)
		}
		wantJSON, err := json.Marshal(generatedSchemas[name])
		if err != nil {
			t.Fatalf("marshal generated schema for %q: %v", name, err)
		}
		if !bytes.Equal(gotJSON, wantJSON) {
			t.Errorf("tool %q: input schema does not match the proto-derived schema\ngot:  %s\nwant: %s",
				name, gotJSON, wantJSON)
		}
	}
}
