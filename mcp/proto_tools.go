// MCP tools derived directly from the proto request messages.
//
// There are NO hand-mirrored input structs here. Every tool's input schema
// is generated from the proto message descriptor (protojson conventions:
// lowerCamelCase field names, enums as their string names, timestamps as RFC
// 3339 strings) and tool arguments are unmarshalled straight into the proto
// request with protojson — which also accepts snake_case names and numeric
// enum values, so both conventions work on the wire.
//
// The consequence: adding a field to a proto request automatically exposes
// it to MCP clients. The two surfaces cannot drift, which is the whole point
// of having the protos. (The schema is additionally strict —
// additionalProperties:false — so typos fail fast for the model.)

package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// protoHandler handles a tool call with the request already unmarshalled
// from the tool arguments.
type protoHandler[T proto.Message] func(ctx context.Context, req T) (*mcp.CallToolResult, error)

// argNormalizer tweaks the raw decoded arguments before they are handed to
// protojson — used for input conveniences (e.g. accepting YYYY-MM-DD dates).
type argNormalizer func(args map[string]any)

// addProtoTool registers a tool whose input schema is derived from the
// request message's descriptor. required lists protojson field names that
// the schema marks as required.
func addProtoTool[T proto.Message](
	server *mcp.Server,
	name, description string,
	req T,
	required []string,
	normalize argNormalizer,
	h protoHandler[T],
) {
	handler := func(ctx context.Context, call *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// Arguments arrive as raw JSON (json.RawMessage). protojson accepts
		// both lowerCamelCase and snake_case field names, string enums and
		// numeric enum values, and RFC 3339 timestamps.
		raw := []byte(call.Params.Arguments)
		if normalize != nil {
			var args map[string]any
			if len(raw) > 0 {
				if err := json.Unmarshal(raw, &args); err != nil {
					return nil, fmt.Errorf("invalid arguments: %v", err)
				}
			}
			normalize(args)
			var err error
			raw, err = json.Marshal(args)
			if err != nil {
				return nil, fmt.Errorf("invalid arguments: %v", err)
			}
		}
		msg := req.ProtoReflect().New().Interface().(T)
		if err := (protojson.UnmarshalOptions{}).Unmarshal(raw, msg); err != nil {
			return isErrorResult(fmt.Sprintf("invalid arguments: %v", err)), nil
		}
		res, err := h(ctx, msg)
		if err != nil {
			// Tool errors are results the model can read and react to, not
			// protocol errors.
			return isErrorResult(err.Error()), nil
		}
		return res, nil
	}
	schema := schemaFromDescriptor(req.ProtoReflect().Descriptor(), required)
	generatedSchemas[name] = schema
	server.AddTool(&mcp.Tool{
		Name:        name,
		Description: description,
		InputSchema: schema,
	}, handler)
}

// generatedSchemas records the schema each tool was registered with, so the
// alignment test can assert the SERVED schema is still the proto-derived one.
var generatedSchemas = map[string]any{}

// isErrorResult wraps an error message as a failed tool result — the model
// sees the text and can correct course (vs a protocol-level error).
func isErrorResult(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: msg}}}
}

// schemaFromDescriptor builds a JSON schema object from a proto message
// descriptor.
func schemaFromDescriptor(md protoreflect.MessageDescriptor, required []string) map[string]any {
	props := map[string]any{}
	fds := md.Fields()
	for i := 0; i < fds.Len(); i++ {
		fd := fds.Get(i)
		props[fd.JSONName()] = fieldSchema(fd)
	}
	out := map[string]any{
		"type":                 "object",
		"properties":           props,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		out["required"] = required
	}
	return out
}

func fieldSchema(fd protoreflect.FieldDescriptor) any {
	s := scalarSchema(fd)
	if fd.IsList() {
		return map[string]any{"type": "array", "items": s}
	}
	return s
}

func scalarSchema(fd protoreflect.FieldDescriptor) any {
	switch fd.Kind() {
	case protoreflect.BoolKind:
		return map[string]any{"type": "boolean"}
	case protoreflect.Int32Kind, protoreflect.Int64Kind,
		protoreflect.Sint32Kind, protoreflect.Sint64Kind,
		protoreflect.Sfixed32Kind, protoreflect.Sfixed64Kind,
		protoreflect.Uint32Kind, protoreflect.Uint64Kind,
		protoreflect.Fixed32Kind, protoreflect.Fixed64Kind:
		return map[string]any{"type": "integer"}
	case protoreflect.DoubleKind, protoreflect.FloatKind:
		return map[string]any{"type": "number"}
	case protoreflect.EnumKind:
		var names []string
		vals := fd.Enum().Values()
		for i := 0; i < vals.Len(); i++ {
			names = append(names, string(vals.Get(i).Name()))
		}
		return map[string]any{"type": "string", "enum": names}
	case protoreflect.MessageKind:
		if fd.Message().FullName() == "google.protobuf.Timestamp" {
			return map[string]any{"type": "string", "format": "date-time"}
		}
		return schemaFromDescriptor(fd.Message(), nil)
	default:
		return map[string]any{"type": "string"}
	}
}
