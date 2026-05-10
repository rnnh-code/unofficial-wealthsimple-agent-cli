# Agent Workflows

This project is meant to be easy for a local AI agent to use.

The human does the sensitive authorization step:

```sh
wealthsimple connect
wealthsimple sync
```

After that, the agent can inspect local read-only data:

```sh
wealthsimple snapshot --json
wealthsimple accounts --json
wealthsimple holdings --json
wealthsimple activity --json
wealthsimple search "TFSA" --json
```

Agents can also use the MCP server:

```sh
wealthsimple-mcp
```

Available MCP tools:

- `accounts`
- `holdings`
- `activity`
- `snapshot`
- `search`

Good agent prompts:

```text
Use the Wealthsimple CLI to summarize my synced portfolio. Stay descriptive. Do not give investment advice.
```

```text
Search my Wealthsimple activity for deposits, withdrawals, and dividend-related rows. Return a concise table.
```

```text
Use the MCP tools to inspect my local Wealthsimple data and tell me what changed since the last sync, if the data supports that.
```

Bad agent prompts:

```text
Buy more of this stock.
```

```text
Move money from one account to another.
```

```text
Log into Wealthsimple with my password.
```

This repo intentionally does not support those actions.
