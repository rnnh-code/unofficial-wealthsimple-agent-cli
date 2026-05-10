package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rnnh-code/unofficial-wealthsimple-agent-cli/internal/domain"
	"github.com/rnnh-code/unofficial-wealthsimple-agent-cli/internal/store"
)

type memorySecrets struct {
	values map[string]string
}

func (m memorySecrets) Get(account string) (string, bool, error) {
	value, ok := m.values[account]
	return value, ok, nil
}

func (m memorySecrets) Set(account, value string) error {
	m.values[account] = value
	return nil
}

func (m memorySecrets) Delete(account string) error {
	delete(m.values, account)
	return nil
}

func TestSnapshotCommandOutputsStableJSON(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "wealthsimple.db")
	s, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer s.Close()
	if err := s.SaveSync(context.Background(), domain.SyncData{
		Accounts: []domain.Account{{ID: "acct-1", Name: "TFSA", InstitutionName: "Wealthsimple", Category: "INVESTMENT", BalanceAmount: 1000, BalanceCurrency: "CAD"}},
		Holdings: []domain.Holding{{AccountID: "acct-1", Symbol: "XEQT.TO", Description: "ETF", Currency: "CAD", MarketValue: 300}},
	}); err != nil {
		t.Fatalf("SaveSync returned error: %v", err)
	}

	var out bytes.Buffer
	root := NewRoot(Config{StorePath: dbPath, Out: &out})
	root.SetArgs([]string{"snapshot", "--json"})
	if err := root.Execute(); err != nil {
		t.Fatalf("snapshot command returned error: %v", err)
	}

	var payload map[string]any
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("snapshot output is not JSON: %v\n%s", err, out.String())
	}
	if payload["account_count"].(float64) != 1 {
		t.Fatalf("account_count = %v", payload["account_count"])
	}
	if strings.Contains(strings.ToLower(out.String()), "advice") {
		t.Fatalf("snapshot should stay descriptive, got %s", out.String())
	}
}

func TestRootDoesNotExposeTradingOrMoneyMovingCommands(t *testing.T) {
	root := NewRoot(Config{StorePath: filepath.Join(t.TempDir(), "db.sqlite"), Out: &bytes.Buffer{}})
	for _, cmd := range root.Commands() {
		name := strings.ToLower(cmd.Name())
		for _, blocked := range []string{"buy", "sell", "trade", "transfer", "order", "cancel"} {
			if strings.Contains(name, blocked) {
				t.Fatalf("command %q exposes blocked action %q", cmd.Name(), blocked)
			}
		}
	}
}

func TestConnectWithExistingUserSecretSkipsRegistration(t *testing.T) {
	var registerCalled bool
	var loginBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/snapTrade/registerUser":
			registerCalled = true
			t.Fatalf("connect should not register when --user-secret is provided")
		case "/snapTrade/login":
			if err := json.NewDecoder(r.Body).Decode(&loginBody); err != nil {
				t.Fatalf("decode login body: %v", err)
			}
			_, _ = w.Write([]byte(`{"redirectURI":"https://connect.snaptrade.test/session","sessionId":"s1"}`))
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()
	t.Setenv("SNAPTRADE_BASE_URL", server.URL)

	secrets := memorySecrets{values: map[string]string{}}
	var out bytes.Buffer
	root := NewRoot(Config{StorePath: filepath.Join(t.TempDir(), "db.sqlite"), Out: &out, Secrets: secrets})
	root.SetArgs([]string{"connect", "--user-id", "rai", "--client-id", "client", "--consumer-key", "consumer", "--user-secret", "existing-secret", "--no-open"})
	if err := root.Execute(); err != nil {
		t.Fatalf("connect returned error: %v", err)
	}
	if registerCalled {
		t.Fatalf("register was called")
	}
	if loginBody["connectionType"] != "read" {
		t.Fatalf("connectionType = %v, want read", loginBody["connectionType"])
	}
	if _, ok := loginBody["broker"]; ok {
		t.Fatalf("connect should not force an unverified broker slug by default: %#v", loginBody["broker"])
	}
	if secrets.values["snaptrade_user_secret"] != "existing-secret" {
		t.Fatalf("user secret was not stored")
	}
}
