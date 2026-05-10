# Security

This project is read-only by design.

- It does not ask for or store a Wealthsimple password.
- It uses SnapTrade's connection portal for Wealthsimple authorization.
- It stores SnapTrade credentials in macOS Keychain.
- It stores synced portfolio data locally in SQLite.
- It does not implement trading, transfers, order placement, order cancellation, or investment advice.

If you publish a fork, do not commit:

- SnapTrade client IDs or consumer keys
- SnapTrade user IDs or user secrets
- SQLite databases
- screenshots or logs containing real holdings, balances, account IDs, or transaction history

If a credential is accidentally shared, rotate it in SnapTrade.
