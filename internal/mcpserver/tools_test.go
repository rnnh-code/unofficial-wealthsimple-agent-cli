package mcpserver

import (
	"strings"
	"testing"
)

func TestToolDefinitionsAreReadOnlyAndMirrorDataCommands(t *testing.T) {
	tools := ToolDefinitions()
	seen := map[string]bool{}
	for _, tool := range tools {
		seen[tool.Name] = true
		if !tool.ReadOnly {
			t.Fatalf("tool %q is not marked read-only", tool.Name)
		}
		name := strings.ToLower(tool.Name)
		for _, blocked := range []string{"buy", "sell", "trade", "transfer", "order", "cancel", "wipe", "connect", "sync"} {
			if strings.Contains(name, blocked) {
				t.Fatalf("tool %q exposes blocked surface %q", tool.Name, blocked)
			}
		}
	}
	for _, want := range []string{"accounts", "holdings", "activity", "snapshot", "search"} {
		if !seen[want] {
			t.Fatalf("missing MCP tool %q", want)
		}
	}
}
