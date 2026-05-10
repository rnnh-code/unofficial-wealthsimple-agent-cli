package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/rnnh-code/unofficial-wealthsimple-agent-cli/internal/domain"
)

func TestStoreSyncSearchSnapshotAndWipe(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "wealthsimple.db")
	s, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer s.Close()

	synced := domain.SyncData{
		Accounts: []domain.Account{{
			ID:              "acct-1",
			Name:            "TFSA",
			InstitutionName: "Wealthsimple",
			Category:        "INVESTMENT",
			BalanceAmount:   1000,
			BalanceCurrency: "CAD",
		}},
		Balances: []domain.Balance{{
			AccountID:   "acct-1",
			Currency:    "CAD",
			Cash:        25,
			BuyingPower: 25,
		}},
		Holdings: []domain.Holding{{
			AccountID:    "acct-1",
			Symbol:       "XEQT.TO",
			RawSymbol:    "XEQT",
			Description:  "iShares Core Equity ETF",
			Currency:     "CAD",
			Units:        10,
			Price:        30,
			MarketValue:  300,
			OpenPnL:      12,
			AveragePrice: 28.8,
		}},
		Activities: []domain.Activity{{
			ID:          "act-1",
			AccountID:   "acct-1",
			TradeDate:   "2026-05-01",
			Type:        "BUY",
			Description: "Bought XEQT",
			Symbol:      "XEQT.TO",
			Units:       10,
			Price:       30,
			Amount:      300,
			Currency:    "CAD",
		}},
	}
	if err := s.SaveSync(context.Background(), synced); err != nil {
		t.Fatalf("SaveSync returned error: %v", err)
	}

	snapshot, err := s.Snapshot(context.Background())
	if err != nil {
		t.Fatalf("Snapshot returned error: %v", err)
	}
	if snapshot.AccountCount != 1 || snapshot.HoldingCount != 1 || snapshot.ActivityCount != 1 {
		t.Fatalf("snapshot counts = %#v", snapshot)
	}
	if snapshot.TotalByCurrency["CAD"] != 1000 {
		t.Fatalf("snapshot total CAD = %v", snapshot.TotalByCurrency["CAD"])
	}

	results, err := s.Search(context.Background(), "equity", 10)
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}
	if len(results) != 1 || results[0].Kind != "holding" || results[0].Title != "XEQT.TO" {
		t.Fatalf("search results = %#v", results)
	}

	if err := s.Wipe(); err != nil {
		t.Fatalf("Wipe returned error: %v", err)
	}
	after, err := s.Snapshot(context.Background())
	if err != nil {
		t.Fatalf("Snapshot after wipe returned error: %v", err)
	}
	if after.AccountCount != 0 || after.HoldingCount != 0 || after.ActivityCount != 0 {
		t.Fatalf("snapshot after wipe = %#v", after)
	}
}
