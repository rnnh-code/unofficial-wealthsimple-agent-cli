# Roadmap

## v1: Public Reference Implementation

The current version is a usable local CLI/MCP reference implementation.

- Bring your own SnapTrade credentials.
- Connect Wealthsimple through SnapTrade's browser portal.
- Sync read-only portfolio data locally.
- Let local agents query the data through CLI JSON or MCP.

## v2: Lower-Friction Setup

Improve setup without changing the safety model.

- Better install instructions.
- Prebuilt releases.
- Cleaner first-run checks.
- More obvious agent configuration examples.

## v3: Hosted Connect Service

The delightful product flow would not require each user to create their own SnapTrade developer account.

That likely needs a small hosted connection service:

```text
CLI -> hosted connect service -> SnapTrade -> Wealthsimple
```

The hosted service would own the SnapTrade app credentials. The CLI would still keep synced portfolio data local and expose only read-only tools.

This is intentionally not part of v1.
