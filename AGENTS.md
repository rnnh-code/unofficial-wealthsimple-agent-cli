# Agent Instructions

This is a public-facing, unofficial Wealthsimple CLI/MCP reference project.

Project goal: make it easy for local AI agents to read and summarize a user's synced Wealthsimple portfolio data, while keeping the human in control and the tool strictly read-only.

Keep all changes aligned with these boundaries:

- Keep the project read-only.
- Do not add trading, transfer, order-placement, order-cancellation, or investment-advice behavior.
- Do not ask for or store Wealthsimple passwords.
- Use SnapTrade's connection portal for Wealthsimple authorization.
- Keep examples synthetic and public-safe.
- Do not commit local SQLite databases, SnapTrade credentials, account IDs, balances, holdings, or activity from real users.
- Keep public wording agent-neutral unless a section is explicitly about one agent client.
- Prefer simple CLI/MCP behavior over app-like complexity.
- Capture meaningful future work in `docs/roadmap.md` instead of scattering TODOs through the code.

Before claiming the repo is ready:

```sh
go test ./...
go vet ./...
go build -o bin/wealthsimple ./cmd/wealthsimple
go build -o bin/wealthsimple-mcp ./cmd/wealthsimple-mcp
```
