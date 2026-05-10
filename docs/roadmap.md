# Roadmap

## Positioning

This project should be positioned as:

> An unofficial, read-only Wealthsimple CLI and MCP server that lets local AI agents safely read your synced portfolio data.

Avoid promising that agents can "use Wealthsimple" in a broad way. That can sound like trading, transfers, or account control. The sharper promise is that agents can inspect, summarize, search, and reason over locally synced Wealthsimple data.

## Current State

The current version is a usable local CLI/MCP reference implementation.

- Bring your own SnapTrade credentials.
- Connect Wealthsimple through SnapTrade's browser portal.
- Sync read-only portfolio data locally.
- Let local agents query the data through CLI JSON or MCP.

## Next: Public Launch Polish

Make the public repo feel trustworthy and easy to try.

- Keep all examples synthetic.
- Add copy-paste MCP configuration examples for common agent clients.
- Add a fake-data demo flow that does not require a real Wealthsimple account.
- Add release binaries so non-Go users can try it.
- Add a short screen recording or GIF of `connect`, `sync`, and `snapshot`.
- Keep the README focused on agents reading local data, not account automation.

## Next: Better Agent Experience

Make it easier for agents to get useful answers from the existing read-only data.

- Keep stable JSON output for `snapshot`, `accounts`, `holdings`, `activity`, and `search`.
- Add MCP tool descriptions that guide agents toward safe summaries.
- Add example prompts for portfolio summary, contribution history, dividends, fees, and stale-data checks.
- Add freshness warnings when data has not been synced recently.
- Add clearer messages when SnapTrade has connected but has not returned accounts yet.

## Next: More Useful Finance Views

Add descriptive views without crossing into financial advice.

- Changes since last sync.
- Contributions and withdrawals summary.
- Dividends, interest, and fees summary.
- Account allocation and concentration view.
- Activity timeline by account.
- Missing-data report for accounts, holdings, balances, and activity.

## Later: Lower-Friction Setup

Improve setup without changing the safety model.

- Better install instructions.
- Prebuilt releases.
- Cleaner first-run checks.
- More obvious agent configuration examples.

## Later: Hosted Connect Service

The delightful product flow would not require each user to create their own SnapTrade developer account.

That likely needs a small hosted connection service:

```text
CLI -> hosted connect service -> SnapTrade -> Wealthsimple
```

The hosted service would own the SnapTrade app credentials. The CLI would still keep synced portfolio data local and expose only read-only tools.

This is intentionally not part of v1.

## Hard Boundaries

- No trading.
- No transfers.
- No order placement or cancellation.
- No Wealthsimple password handling.
- No investment advice.
- No real user data in the public repo.
