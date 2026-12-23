package mcp

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestSendNotificationMetadataSchema(t *testing.T) {
	server := NewServer(nil, "").MCPServer()
	response := server.HandleMessage(t.Context(), json.RawMessage(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	listed, ok := response.(mcp.JSONRPCResponse)
	if !ok {
		t.Fatalf("tools/list failed: %#v", response)
	}
	result, ok := listed.Result.(mcp.ListToolsResult)
	if !ok {
		t.Fatalf("unexpected tools/list result: %#v", listed.Result)
	}
	for _, tool := range result.Tools {
		if tool.Name != "send-notification" {
			continue
		}
		if slices.Contains(tool.InputSchema.Required, "metadata") {
			t.Error("metadata should be optional")
		}
		metadata, _ := tool.InputSchema.Properties["metadata"].(map[string]any)
		required, _ := metadata["required"].([]string)
		if metadata["type"] != "object" || len(required) != 0 {
			t.Error("metadata should allow an empty object")
		}
		properties, _ := metadata["properties"].(map[string]any)
		for name, wantType := range map[string]string{
			"format":    "string",
			"from_name": "string",
			"group":     "string",
			"badge":     "integer",
		} {
			property, _ := properties[name].(map[string]any)
			if property["type"] != wantType {
				t.Errorf("metadata.%s schema = %v, want type %s", name, property, wantType)
			}
		}
		return
	}
	t.Fatal("send-notification missing from tools/list")
}
