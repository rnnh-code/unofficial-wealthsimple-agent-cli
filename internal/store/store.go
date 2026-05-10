package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/rnnh-code/unofficial-wealthsimple-agent-cli/internal/domain"

	_ "modernc.org/sqlite"
)

type Store struct {
	db   *sql.DB
	path string
}

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}
	db, err := sql.Open("sqlite", path+"?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=ON")
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}
	s := &Store{db: db, path: path}
	if err := s.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func OpenReadOnly(path string) (*Store, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro&_busy_timeout=5000&_foreign_keys=ON")
	if err != nil {
		return nil, fmt.Errorf("open sqlite database read-only: %w", err)
	}
	return &Store{db: db, path: path}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Path() string {
	return s.path
}

func (s *Store) migrate(ctx context.Context) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS sync_meta (id INTEGER PRIMARY KEY CHECK (id = 1), synced_at TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS accounts (
			id TEXT PRIMARY KEY,
			name TEXT,
			number TEXT,
			institution_name TEXT,
			status TEXT,
			raw_type TEXT,
			category TEXT,
			balance_amount REAL,
			balance_currency TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS balances (
			account_id TEXT NOT NULL,
			currency TEXT NOT NULL,
			cash REAL,
			buying_power REAL,
			PRIMARY KEY (account_id, currency)
		)`,
		`CREATE TABLE IF NOT EXISTS holdings (
			account_id TEXT NOT NULL,
			symbol TEXT NOT NULL,
			raw_symbol TEXT,
			description TEXT,
			currency TEXT,
			units REAL,
			price REAL,
			market_value REAL,
			open_pnl REAL,
			average_price REAL,
			PRIMARY KEY (account_id, symbol)
		)`,
		`CREATE TABLE IF NOT EXISTS activities (
			id TEXT PRIMARY KEY,
			account_id TEXT,
			trade_date TEXT,
			settlement_date TEXT,
			type TEXT,
			description TEXT,
			symbol TEXT,
			units REAL,
			price REAL,
			amount REAL,
			currency TEXT
		)`,
	}
	for _, stmt := range statements {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("migrate sqlite schema: %w", err)
		}
	}
	return nil
}

func (s *Store) SaveSync(ctx context.Context, data domain.SyncData) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, table := range []string{"accounts", "balances", "holdings", "activities"} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table); err != nil {
			return fmt.Errorf("clear %s: %w", table, err)
		}
	}

	for _, a := range data.Accounts {
		_, err := tx.ExecContext(ctx, `INSERT INTO accounts
			(id, name, number, institution_name, status, raw_type, category, balance_amount, balance_currency)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			a.ID, a.Name, a.Number, a.InstitutionName, a.Status, a.RawType, a.Category, a.BalanceAmount, a.BalanceCurrency)
		if err != nil {
			return fmt.Errorf("insert account %s: %w", a.ID, err)
		}
	}
	for _, b := range data.Balances {
		_, err := tx.ExecContext(ctx, `INSERT INTO balances (account_id, currency, cash, buying_power) VALUES (?, ?, ?, ?)`,
			b.AccountID, b.Currency, b.Cash, b.BuyingPower)
		if err != nil {
			return fmt.Errorf("insert balance %s/%s: %w", b.AccountID, b.Currency, err)
		}
	}
	for _, h := range data.Holdings {
		_, err := tx.ExecContext(ctx, `INSERT INTO holdings
			(account_id, symbol, raw_symbol, description, currency, units, price, market_value, open_pnl, average_price)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			h.AccountID, h.Symbol, h.RawSymbol, h.Description, h.Currency, h.Units, h.Price, h.MarketValue, h.OpenPnL, h.AveragePrice)
		if err != nil {
			return fmt.Errorf("insert holding %s/%s: %w", h.AccountID, h.Symbol, err)
		}
	}
	for _, a := range data.Activities {
		id := a.ID
		if id == "" {
			id = fmt.Sprintf("%s:%s:%s:%s:%g", a.AccountID, a.TradeDate, a.Type, a.Symbol, a.Amount)
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO activities
			(id, account_id, trade_date, settlement_date, type, description, symbol, units, price, amount, currency)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			id, a.AccountID, a.TradeDate, a.SettleDate, a.Type, a.Description, a.Symbol, a.Units, a.Price, a.Amount, a.Currency)
		if err != nil {
			return fmt.Errorf("insert activity %s: %w", id, err)
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO sync_meta (id, synced_at) VALUES (1, ?)
		ON CONFLICT(id) DO UPDATE SET synced_at=excluded.synced_at`, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("update sync metadata: %w", err)
	}
	return tx.Commit()
}

func (s *Store) ListAccounts(ctx context.Context) ([]domain.Account, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, number, institution_name, status, raw_type, category, balance_amount, balance_currency FROM accounts ORDER BY institution_name, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Account
	for rows.Next() {
		var a domain.Account
		if err := rows.Scan(&a.ID, &a.Name, &a.Number, &a.InstitutionName, &a.Status, &a.RawType, &a.Category, &a.BalanceAmount, &a.BalanceCurrency); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) ListHoldings(ctx context.Context) ([]domain.Holding, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT account_id, symbol, raw_symbol, description, currency, units, price, market_value, open_pnl, average_price FROM holdings ORDER BY market_value DESC, symbol`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Holding
	for rows.Next() {
		var h domain.Holding
		if err := rows.Scan(&h.AccountID, &h.Symbol, &h.RawSymbol, &h.Description, &h.Currency, &h.Units, &h.Price, &h.MarketValue, &h.OpenPnL, &h.AveragePrice); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func (s *Store) ListActivities(ctx context.Context) ([]domain.Activity, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, account_id, trade_date, settlement_date, type, description, symbol, units, price, amount, currency FROM activities ORDER BY trade_date DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Activity
	for rows.Next() {
		var a domain.Activity
		if err := rows.Scan(&a.ID, &a.AccountID, &a.TradeDate, &a.SettleDate, &a.Type, &a.Description, &a.Symbol, &a.Units, &a.Price, &a.Amount, &a.Currency); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) Snapshot(ctx context.Context) (domain.Snapshot, error) {
	accounts, err := s.ListAccounts(ctx)
	if err != nil {
		return domain.Snapshot{}, err
	}
	holdings, err := s.ListHoldings(ctx)
	if err != nil {
		return domain.Snapshot{}, err
	}
	activities, err := s.ListActivities(ctx)
	if err != nil {
		return domain.Snapshot{}, err
	}
	totals := map[string]float64{}
	for _, a := range accounts {
		if a.BalanceCurrency != "" {
			totals[a.BalanceCurrency] += a.BalanceAmount
		}
	}
	sort.SliceStable(holdings, func(i, j int) bool { return holdings[i].MarketValue > holdings[j].MarketValue })
	if len(holdings) > 10 {
		holdings = holdings[:10]
	}
	if len(activities) > 10 {
		activities = activities[:10]
	}
	return domain.Snapshot{
		AccountCount:    len(accounts),
		HoldingCount:    countRows(ctx, s.db, "holdings"),
		ActivityCount:   countRows(ctx, s.db, "activities"),
		TotalByCurrency: totals,
		TopHoldings:     holdings,
		RecentActivity:  activities,
	}, nil
}

func countRows(ctx context.Context, db *sql.DB, table string) int {
	var n int
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table).Scan(&n)
	return n
}

func (s *Store) Search(ctx context.Context, query string, limit int) ([]domain.SearchResult, error) {
	if limit <= 0 {
		limit = 25
	}
	pattern := "%" + strings.ToLower(query) + "%"
	rows, err := s.db.QueryContext(ctx, `
		SELECT 'account', name, institution_name, id, '' FROM accounts
		WHERE lower(name || ' ' || institution_name || ' ' || raw_type || ' ' || category) LIKE ?
		UNION ALL
		SELECT 'holding', symbol, description, account_id, '' FROM holdings
		WHERE lower(symbol || ' ' || raw_symbol || ' ' || description) LIKE ?
		UNION ALL
		SELECT 'activity', type, description || ' ' || symbol, account_id, trade_date FROM activities
		WHERE lower(type || ' ' || description || ' ' || symbol) LIKE ?
		LIMIT ?`, pattern, pattern, pattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.SearchResult
	for rows.Next() {
		var r domain.SearchResult
		if err := rows.Scan(&r.Kind, &r.Title, &r.Subtitle, &r.AccountID, &r.Date); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) Wipe() error {
	for _, table := range []string{"sync_meta", "accounts", "balances", "holdings", "activities"} {
		if _, err := s.db.Exec("DELETE FROM " + table); err != nil {
			return fmt.Errorf("wipe %s: %w", table, err)
		}
	}
	return nil
}
