package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	mcplib "github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/rnnh-code/unofficial-wealthsimple-agent-cli/internal/store"
)

type ToolMeta struct {
	Name     string
	ReadOnly bool
}

func ToolDefinitions() []ToolMeta {
	return []ToolMeta{
		{Name: "accounts", ReadOnly: true},
		{Name: "holdings", ReadOnly: true},
		{Name: "activity", ReadOnly: true},
		{Name: "snapshot", ReadOnly: true},
		{Name: "search", ReadOnly: true},
	}
}

func NewServer(storePath string) *server.MCPServer {
	s := server.NewMCPServer(
		"Wealthsimple Personal Finance",
		"0.1.0",
		server.WithToolCapabilities(false),
	)
	RegisterTools(s, storePath)
	return s
}

func RegisterTools(s *server.MCPServer, storePath string) {
	s.AddTool(
		mcplib.NewTool("accounts",
			mcplib.WithDescription("List synced Wealthsimple investment accounts from the local read-only database."),
			mcplib.WithReadOnlyHintAnnotation(true),
			mcplib.WithDestructiveHintAnnotation(false),
		),
		localDataHandler(storePath, func(ctx context.Context, st *store.Store, args map[string]any) (any, error) {
			return st.ListAccounts(ctx)
		}),
	)
	s.AddTool(
		mcplib.NewTool("holdings",
			mcplib.WithDescription("List synced Wealthsimple holdings from the local read-only database."),
			mcplib.WithReadOnlyHintAnnotation(true),
			mcplib.WithDestructiveHintAnnotation(false),
		),
		localDataHandler(storePath, func(ctx context.Context, st *store.Store, args map[string]any) (any, error) {
			return st.ListHoldings(ctx)
		}),
	)
	s.AddTool(
		mcplib.NewTool("activity",
			mcplib.WithDescription("List synced Wealthsimple account activity from the local read-only database."),
			mcplib.WithReadOnlyHintAnnotation(true),
			mcplib.WithDestructiveHintAnnotation(false),
		),
		localDataHandler(storePath, func(ctx context.Context, st *store.Store, args map[string]any) (any, error) {
			return st.ListActivities(ctx)
		}),
	)
	s.AddTool(
		mcplib.NewTool("snapshot",
			mcplib.WithDescription("Show a descriptive portfolio snapshot from synced Wealthsimple data. This is not investment advice."),
			mcplib.WithReadOnlyHintAnnotation(true),
			mcplib.WithDestructiveHintAnnotation(false),
		),
		localDataHandler(storePath, func(ctx context.Context, st *store.Store, args map[string]any) (any, error) {
			return st.Snapshot(ctx)
		}),
	)
	s.AddTool(
		mcplib.NewTool("search",
			mcplib.WithDescription("Search synced accounts, holdings, and activity in the local read-only database."),
			mcplib.WithString("query", mcplib.Required(), mcplib.Description("Search query")),
			mcplib.WithNumber("limit", mcplib.Description("Maximum results; default 25")),
			mcplib.WithReadOnlyHintAnnotation(true),
			mcplib.WithDestructiveHintAnnotation(false),
		),
		localDataHandler(storePath, func(ctx context.Context, st *store.Store, args map[string]any) (any, error) {
			query, _ := args["query"].(string)
			limit := 25
			switch v := args["limit"].(type) {
			case float64:
				limit = int(v)
			case int:
				limit = v
			}
			return st.Search(ctx, query, limit)
		}),
	)
}

type dataHandler func(context.Context, *store.Store, map[string]any) (any, error)

func localDataHandler(storePath string, fn dataHandler) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
		if _, err := os.Stat(storePath); err != nil {
			return mcplib.NewToolResultError(fmt.Sprintf("local Wealthsimple database not found at %s; run `wealthsimple sync` first", storePath)), nil
		}
		st, err := store.OpenReadOnly(storePath)
		if err != nil {
			return mcplib.NewToolResultError(err.Error()), nil
		}
		defer st.Close()
		result, err := fn(ctx, st, req.GetArguments())
		if err != nil {
			return mcplib.NewToolResultError(err.Error()), nil
		}
		b, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return mcplib.NewToolResultError(err.Error()), nil
		}
		return mcplib.NewToolResultText(string(b)), nil
	}
}
