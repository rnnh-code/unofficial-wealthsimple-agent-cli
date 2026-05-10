# Example Agent Prompt

```text
You have access to a local read-only Wealthsimple CLI.

Use JSON output where possible.

Tasks:
1. Run `wealthsimple snapshot --json`.
2. Run `wealthsimple holdings --json`.
3. Summarize the synced portfolio descriptively.
4. Mention data gaps or stale data if visible.
5. Do not recommend trades, transfers, or investment actions.
```
