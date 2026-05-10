package snaptrade

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoginPortalRequestsReadOnlyWealthsimpleConnection(t *testing.T) {
	var captured map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/snapTrade/login" {
			t.Fatalf("path = %s, want /api/v1/snapTrade/login", r.URL.Path)
		}
		if r.URL.Query().Get("userId") != "rai" {
			t.Fatalf("missing userId query")
		}
		if r.URL.Query().Get("userSecret") != "secret" {
			t.Fatalf("missing userSecret query")
		}
		if r.Header.Get("Signature") == "" {
			t.Fatalf("missing Signature header")
		}
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		_, _ = w.Write([]byte(`{"redirectURI":"https://connect.snaptrade.test/session","sessionId":"s1"}`))
	}))
	defer server.Close()

	client := NewClient(Config{
		BaseURL:     server.URL + "/api/v1",
		ClientID:    "client",
		ConsumerKey: "consumer",
		UserID:      "rai",
		UserSecret:  "secret",
	})

	got, err := client.LoginPortal(context.Background(), LoginOptions{Broker: "WEALTHSIMPLE"})
	if err != nil {
		t.Fatalf("LoginPortal returned error: %v", err)
	}
	if got.RedirectURI != "https://connect.snaptrade.test/session" {
		t.Fatalf("redirectURI = %q", got.RedirectURI)
	}
	if captured["connectionType"] != "read" {
		t.Fatalf("connectionType = %v, want read", captured["connectionType"])
	}
	body, _ := json.Marshal(captured)
	if strings.Contains(strings.ToLower(string(body)), "trade") {
		t.Fatalf("request body must not request trading access: %s", body)
	}
}

func TestSyncPullsReadOnlyInvestmentData(t *testing.T) {
	calls := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls[r.URL.Path]++
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/accounts":
			_, _ = w.Write([]byte(`[
				{"id":"acct-invest","institution_name":"Wealthsimple Trade","name":"TFSA","account_category":"","raw_type":"TFSA","status":"open","balance":{"total":{"amount":1500.25,"currency":"CAD"}}},
				{"id":"acct-cash","institution_name":"Wealthsimple Trade","name":"Cash","account_category":"","raw_type":"CASH","status":"open","balance":{"total":{"amount":25,"currency":"CAD"}}},
				{"id":"acct-closed","institution_name":"Wealthsimple Trade","name":"RRSP","account_category":"","raw_type":"RRSP","status":"closed","balance":{"total":{"amount":250,"currency":"CAD"}}}
			]`))
		case "/api/v1/accounts/acct-invest/balances":
			_, _ = w.Write([]byte(`[{"currency":{"code":"CAD","name":"Canadian Dollar"},"cash":42.50,"buying_power":42.50}]`))
		case "/api/v1/accounts/acct-invest/positions":
			_, _ = w.Write([]byte(`[{"symbol":{"symbol":{"symbol":"XEQT.TO","raw_symbol":"XEQT","description":"iShares Core Equity ETF","currency":{"code":"CAD"}}},"units":10,"price":30,"market_value":300}]`))
		case "/api/v1/accounts/acct-invest/activities":
			_, _ = w.Write([]byte(`{"data":[{"id":"act-1","account":{"id":"acct-invest"},"trade_date":"2026-05-01","type":"BUY","description":"Bought XEQT","symbol":{"symbol":"XEQT.TO"},"units":10,"price":30,"amount":300,"currency":{"code":"CAD"}}],"pagination":{"offset":0,"limit":1000,"total":1}}`))
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	client := NewClient(Config{
		BaseURL:     server.URL + "/api/v1",
		ClientID:    "client",
		ConsumerKey: "consumer",
		UserID:      "rai",
		UserSecret:  "secret",
	})

	data, err := client.SyncInvestmentData(context.Background())
	if err != nil {
		t.Fatalf("SyncInvestmentData returned error: %v", err)
	}
	if len(data.Accounts) != 1 || data.Accounts[0].ID != "acct-invest" {
		t.Fatalf("accounts = %#v, want only investment account", data.Accounts)
	}
	if len(data.Holdings) != 1 || data.Holdings[0].Symbol != "XEQT.TO" {
		t.Fatalf("holdings = %#v", data.Holdings)
	}
	if len(data.Activities) != 1 || data.Activities[0].Type != "BUY" {
		t.Fatalf("activities = %#v", data.Activities)
	}
	if calls["/api/v1/accounts/acct-cash/balances"] != 0 || calls["/api/v1/accounts/acct-closed/balances"] != 0 {
		t.Fatalf("sync should not pull cash or closed account details")
	}
}
