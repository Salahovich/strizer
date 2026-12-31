package agent

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestToolsPassThroughTheDoor(t *testing.T) {
	// The path of a socket cannot be long.
	folder, err := os.MkdirTemp("", "str")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(folder)
	var got Request
	listener, err := Listen(folder, func(_ context.Context, request Request) Reply {
		got = request
		if request.Do == Findings {
			return Reply{Problem: "Scan it first."}
		}
		return Reply{Result: json.RawMessage(`{"ok":true}`)}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	here, there := mcp.NewInMemoryTransports()
	if _, err := New(folder, "cursor").server("1.2.3").Connect(t.Context(), here, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "claude-code", Version: "1"}, nil).Connect(t.Context(), there, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	tools, err := session.ListTools(t.Context(), nil)
	if err != nil || len(tools.Tools) != len(Tools) {
		t.Fatal(tools, err)
	}
	for _, tool := range tools.Tools {
		if !slices.Contains(Tools, tool.Name) {
			t.Error("nobody has looked at whether this can do harm:", tool.Name)
		}
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint && (tool.Annotations.DestructiveHint == nil || *tool.Annotations.DestructiveHint) {
			t.Error("does not say that it is harmless:", tool.Name)
		}
	}
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: Folder, Arguments: map[string]any{"path": `C:\Users`}})
	if err != nil || result.IsError || got.Do != Folder || got.Agent != "Claude Code" || !strings.Contains(string(got.With), `C:\\Users`) {
		t.Errorf("%+v %+v %v", result, got, err)
	}
	result, err = session.CallTool(t.Context(), &mcp.CallToolParams{Name: Findings, Arguments: map[string]any{"drive": `C:\`}})
	if err != nil || !result.IsError || result.Content[0].(*mcp.TextContent).Text != "Scan it first." {
		t.Errorf("%+v %v", result, err)
	}
}
