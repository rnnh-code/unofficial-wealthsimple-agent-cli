package main

import (
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/server"

	"github.com/rnnh-code/unofficial-wealthsimple-agent-cli/internal/mcpserver"
	"github.com/rnnh-code/unofficial-wealthsimple-agent-cli/internal/paths"
)

func main() {
	if err := server.ServeStdio(mcpserver.NewServer(paths.StorePath())); err != nil {
		fmt.Fprintf(os.Stderr, "MCP server error: %v\n", err)
		os.Exit(1)
	}
}
