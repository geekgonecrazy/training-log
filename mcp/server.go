// Package mcp wires the training-log API into an MCP server.
//
// The tool surface is GENERATED from the protos (see
// models/traininglog/v1/service.pb.mcp.go, produced by protoc-gen-mcp-tools
// during `make proto`): request schemas come from the proto descriptors, so
// the MCP surface cannot drift from the API — adding a field to a proto
// request exposes it to MCP clients with no code changes here.
//
// What lives in this package is policy, not shape: OAuth scope enforcement
// and per-tool defaults (idempotency keys, timestamps, status).
package mcp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"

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

// New builds the MCP server with all tools registered.
func New(training *controllers.TrainingController, logger *slog.Logger) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "training-log",
		Version: "1.0.0",
	}, &mcp.ServerOptions{
		Instructions: "Personal training log. Read tools report on exercises, " +
			"routines, sessions and progression; write tools log completed work. " +
			"All identifiers are stable numeric IDs from the read tools.",
	})

	schemas := traininglogv1.RegisterTrainingServiceMCPTools(server, training, &traininglogv1.MCPToolsOptions{
		Scoper: func(ctx context.Context, scope string) error {
			return requireScope(ctx, scope)
		},
		Interceptor: defaultsInterceptor,
	})

	logger.Info("mcp server initialized", "tools", len(schemas))
	return server
}

// errorResult wraps an error message as a failed tool result — the model
// sees the text and can correct course (vs a protocol-level error).
func errorResult(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: msg}},
	}
}

// toolsWithDefaults are the generated tools the interceptor adds policy to;
// every other tool passes through untouched.
var toolsWithDefaults = map[string]bool{
	"log_session":    true,
	"start_exercise": true,
	"end_exercise":   true,
	"list_sessions":  true,
}

// defaultsInterceptor injects the per-tool defaults the protos leave open:
// server-generated idempotency keys and timestamps, and status defaults for
// the start/end exercise flow.
func defaultsInterceptor(toolName string, next mcp.ToolHandler) mcp.ToolHandler {
	if !toolsWithDefaults[toolName] {
		return next
	}
	return func(ctx context.Context, call *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args map[string]any
		if len(call.Params.Arguments) > 0 {
			if err := json.Unmarshal(call.Params.Arguments, &args); err != nil {
				return errorResult(fmt.Sprintf("invalid arguments: %v", err)), nil
			}
		}

		switch toolName {
		case "log_session", "start_exercise":
			setDefaultString(args, "clientId", func() string { return "mcp-" + newIdempotencyKey() })
			setDefaultString(args, "startedAt", func() string { return time.Now().UTC().Format(time.RFC3339) })
			if toolName == "start_exercise" {
				setDefaultString(args, "status", func() string { return "SESSION_STATUS_IN_PROGRESS" })
			}
		case "end_exercise":
			setDefaultString(args, "endedAt", func() string { return time.Now().UTC().Format(time.RFC3339) })
			setDefaultString(args, "status", func() string { return "SESSION_STATUS_COMPLETED" })
		case "list_sessions":
			// protojson wants full RFC 3339, but YYYY-MM-DD is friendlier for
			// an LLM — expand date-only values to midnight boundaries (`to`
			// is exclusive, so it gets the full day).
			expandDate(args, "from", false)
			expandDate(args, "to", true)
		}

		raw, err := json.Marshal(args)
		if err != nil {
			return errorResult(fmt.Sprintf("invalid arguments: %v", err)), nil
		}
		call.Params.Arguments = raw
		return next(ctx, call)
	}
}

func setDefaultString(args map[string]any, key string, gen func() string) {
	if _, ok := args[key]; !ok {
		if args == nil {
			args = map[string]any{}
		}
		args[key] = gen()
	}
}

func expandDate(args map[string]any, key string, endOfDay bool) {
	s, ok := args[key].(string)
	if !ok || len(s) != 10 || s[4] != '-' {
		return
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return
	}
	if endOfDay {
		t = t.Add(24 * time.Hour) // `to` is exclusive
	}
	args[key] = t.Format(time.RFC3339)
}

func newIdempotencyKey() string {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		// Crypto failure is unrecoverable; a timestamp key still dedupes
		// within a retry storm.
		return fmt.Sprintf("fallback-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}
