// Package mcp exposes the training log over the Model Context Protocol.
//
// The server is mounted at /mcp on the same listener as the REST gateway and
// runs in stateless mode: every request is one JSON-RPC exchange handled by an
// ephemeral session — no session store, no server-initiated messages.
//
// Authentication happens before the MCP layer (middleware.MCPAuth): requests
// arrive with validated RFC 9068 access-token claims in the context. Tool
// handlers enforce scopes (read/write) and call the gRPC controllers
// directly, in-process — the same shape as the grpc-gateway's REST surface.
package mcp

import (
	"fmt"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/geekgonecrazy/training-log/controllers"
)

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

	registerReadTools(server, training)
	registerWriteTools(server, training)
	registerRunAndCrudTools(server, training)

	logger.Info("mcp server initialized", "tools", 22)
	return server
}

// protoText renders a protobuf response as JSON text content for the model.
func protoText(v proto.Message) (*mcp.CallToolResult, any, error) {
	b, err := protojson.MarshalOptions{EmitUnpopulated: false}.Marshal(v)
	if err != nil {
		return nil, nil, fmt.Errorf("encode response: %w", err)
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(b)}}}, nil, nil
}
