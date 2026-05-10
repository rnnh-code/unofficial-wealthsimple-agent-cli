# Unofficial Wealthsimple Agent CLI

Unofficial read-only Wealthsimple CLI + MCP server for giving local AI agents structured access to your own portfolio data.

Connect Wealthsimple once, sync your data locally, then let any local AI agent query it through normal terminal commands or MCP tools.

The promise is simple: point an agent at your synced Wealthsimple data without giving it your Wealthsimple password or any ability to trade.

```sh
wealthsimple sync
wealthsimple snapshot
wealthsimple holdings --json
wealthsimple search "TFSA" --json
```

## What This Is

This is a working reference implementation for agent-readable personal finance data.

- Unofficial and not affiliated with Wealthsimple
- Read-only
- No trading, transfers, orders, or cancellation commands
- No investment advice
- Does not handle your Wealthsimple password
- Uses SnapTrade as the Wealthsimple connection layer
- Stores synced data locally in SQLite
- Exposes both CLI commands and MCP tools

The first version is for builders and agent users who are comfortable with local CLIs. The longer-term product direction is a more seamless `wealthsimple connect` flow that does not require users to know about SnapTrade credentials.

## Why It Exists

AI agents are much more useful when they can work with structured local data instead of screenshots, PDFs, or messy exports.

This project turns Wealthsimple portfolio data into a local read-only data layer that an agent can safely inspect.

Example agent tasks:

- "Summarize my synced portfolio."
- "Search activity for contributions and withdrawals."
- "Show my top holdings from local data."
- "Find recent dividend-related activity."
- "Tell me what data is available and what is missing."

The agent can observe and summarize. It cannot trade.

## For Agent Builders

This repo is meant to be usable code, not just a demo.

An agent builder can:

- Clone the repo.
- Build the CLI and MCP server.
- Connect their own Wealthsimple account through the browser portal.
- Run `wealthsimple sync` when they want fresh data.
- Give their agent either CLI commands with `--json` output or the MCP server tools.

That keeps the agent experience simple: agents get structured personal finance data, while the human keeps control of connection, refresh, local storage, and deletion.

## How It Works

```text
Wealthsimple -> SnapTrade connection portal -> local CLI sync -> SQLite -> CLI/MCP -> agent
```

The human completes the secure browser connection. The CLI then syncs read-only account, holding, balance, and activity data into a local database.

## Install

Requirements:

- macOS
- Go 1.25.5 or newer through Go toolchain auto-download
- SnapTrade developer credentials for v1

Build locally:

```sh
git clone https://github.com/rnnh-code/unofficial-wealthsimple-agent-cli.git
cd unofficial-wealthsimple-agent-cli

go build -o bin/wealthsimple ./cmd/wealthsimple
go build -o bin/wealthsimple-mcp ./cmd/wealthsimple-mcp
```

## First Run

For v1, you need SnapTrade credentials:

- `SNAPTRADE_CLIENT_ID`
- `SNAPTRADE_CONSUMER_KEY`

Then connect:

```sh
bin/wealthsimple connect \
  --user-id "your-stable-local-user-id" \
  --client-id "$SNAPTRADE_CLIENT_ID" \
  --consumer-key "$SNAPTRADE_CONSUMER_KEY"
```

The CLI opens the SnapTrade connection portal. Choose Wealthsimple in the browser and complete the authorization.

If you already have a SnapTrade user secret:

```sh
bin/wealthsimple connect \
  --user-id "your-existing-snaptrade-user-id" \
  --user-secret "$SNAPTRADE_USER_SECRET" \
  --client-id "$SNAPTRADE_CLIENT_ID" \
  --consumer-key "$SNAPTRADE_CONSUMER_KEY"
```

Secrets are stored in macOS Keychain under the `wealthsimple-cli` service.

## Daily Use

Refresh local data on demand:

```sh
bin/wealthsimple sync
```

Inspect synced data:

```sh
bin/wealthsimple snapshot
bin/wealthsimple accounts
bin/wealthsimple holdings
bin/wealthsimple activity
bin/wealthsimple search "TFSA"
```

Use JSON for agents:

```sh
bin/wealthsimple snapshot --json
bin/wealthsimple holdings --json
bin/wealthsimple activity --json
```

Check setup without printing secrets:

```sh
bin/wealthsimple doctor
```

Delete local synced finance data:

```sh
bin/wealthsimple wipe
```

`wipe` does not delete Keychain credentials.

## MCP

Run the MCP server:

```sh
bin/wealthsimple-mcp
```

Read-only MCP tools:

- `accounts`
- `holdings`
- `activity`
- `snapshot`
- `search`

The MCP server intentionally does not expose `connect`, `sync`, `wipe`, trading, transfers, orders, or cancellation tools.

See [Agent Workflows](docs/agent-workflows.md) for prompt examples.

## Local Data

Default database path:

```text
~/Library/Application Support/wealthsimple-cli/wealthsimple.db
```

Override it for testing:

```sh
export WEALTHSIMPLE_DB_PATH=/tmp/wealthsimple.db
```

Do not commit the database. It can contain real holdings, account IDs, and activity history.

## Example Output

See [examples/snapshot.json](examples/snapshot.json) for fake, public-safe output.

## Roadmap

The current version is a usable local reference implementation for agent-readable Wealthsimple data.

Future versions could make setup feel more like a consumer product by adding a hosted connect service:

```text
CLI -> hosted connect service -> SnapTrade -> Wealthsimple
```

That would let users run `wealthsimple connect` without creating their own SnapTrade developer account. See [Roadmap](docs/roadmap.md).

## Development

```sh
go test ./...
go vet ./...
go build -o bin/wealthsimple ./cmd/wealthsimple
go build -o bin/wealthsimple-mcp ./cmd/wealthsimple-mcp
```

The read-only SnapTrade subset spec used for scaffolding lives at:

```text
spec/snaptrade-wealthsimple-readonly.openapi.yaml
```

## Security

Read [SECURITY.md](SECURITY.md).

Short version:

- Do not paste or commit SnapTrade secrets.
- Do not commit local SQLite databases.
- Rotate credentials if they are exposed.
- This project is read-only and does not handle Wealthsimple passwords.

## Disclaimer

This project is unofficial and is not affiliated with, endorsed by, or sponsored by Wealthsimple or SnapTrade. It is a reference implementation for local, read-only portfolio data access. It does not provide financial advice.
