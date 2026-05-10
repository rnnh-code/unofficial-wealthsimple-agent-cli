package snaptrade

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/rnnh-code/unofficial-wealthsimple-agent-cli/internal/domain"
)

type Config struct {
	BaseURL     string
	ClientID    string
	ConsumerKey string
	UserID      string
	UserSecret  string
	HTTPClient  *http.Client
}

type Client struct {
	cfg Config
}

type LoginOptions struct {
	Broker          string
	CustomRedirect  string
	ImmediateReturn bool
}

type PortalSession struct {
	RedirectURI string `json:"redirectURI"`
	SessionID   string `json:"sessionId"`
}

func NewClient(cfg Config) *Client {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.snaptrade.com/api/v1"
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 30 * time.Second}
	}
	return &Client{cfg: cfg}
}

func (c *Client) RegisterUser(ctx context.Context, userID string) (string, error) {
	var response struct {
		UserID     string `json:"userId"`
		UserSecret string `json:"userSecret"`
	}
	if err := c.do(ctx, http.MethodPost, "/snapTrade/registerUser", nil, map[string]any{"userId": userID}, &response); err != nil {
		return "", err
	}
	return response.UserSecret, nil
}

func (c *Client) LoginPortal(ctx context.Context, opts LoginOptions) (PortalSession, error) {
	body := map[string]any{
		"connectionType": "read",
	}
	if opts.Broker != "" {
		body["broker"] = opts.Broker
	}
	if opts.CustomRedirect != "" {
		body["customRedirect"] = opts.CustomRedirect
	}
	if opts.ImmediateReturn {
		body["immediateRedirect"] = true
	}
	var session PortalSession
	if err := c.do(ctx, http.MethodPost, "/snapTrade/login", c.userQuery(), body, &session); err != nil {
		return PortalSession{}, err
	}
	return session, nil
}

func (c *Client) SyncInvestmentData(ctx context.Context) (domain.SyncData, error) {
	var rawAccounts []snapAccount
	if err := c.do(ctx, http.MethodGet, "/accounts", c.userQuery(), nil, &rawAccounts); err != nil {
		return domain.SyncData{}, err
	}

	var data domain.SyncData
	for _, raw := range rawAccounts {
		acct := raw.toDomain()
		if !shouldSyncInvestmentAccount(acct) {
			continue
		}
		data.Accounts = append(data.Accounts, acct)

		var rawBalances []snapBalance
		if err := c.do(ctx, http.MethodGet, "/accounts/"+url.PathEscape(acct.ID)+"/balances", c.userQuery(), nil, &rawBalances); err != nil {
			return domain.SyncData{}, err
		}
		for _, b := range rawBalances {
			data.Balances = append(data.Balances, b.toDomain(acct.ID))
		}

		var rawPositions []snapPosition
		if err := c.do(ctx, http.MethodGet, "/accounts/"+url.PathEscape(acct.ID)+"/positions", c.userQuery(), nil, &rawPositions); err != nil {
			return domain.SyncData{}, err
		}
		for _, p := range rawPositions {
			data.Holdings = append(data.Holdings, p.toDomain(acct.ID))
		}

		for offset := 0; ; offset += 1000 {
			q := c.userQuery()
			q.Set("offset", strconv.Itoa(offset))
			q.Set("limit", "1000")
			var rawActivities json.RawMessage
			if err := c.do(ctx, http.MethodGet, "/accounts/"+url.PathEscape(acct.ID)+"/activities", q, nil, &rawActivities); err != nil {
				return domain.SyncData{}, err
			}
			activities, hasMore, err := parseActivities(rawActivities, 1000)
			if err != nil {
				return domain.SyncData{}, err
			}
			for _, a := range activities {
				data.Activities = append(data.Activities, a.toDomain(acct.ID))
			}
			if !hasMore {
				break
			}
		}
	}
	return data, nil
}

func (c *Client) Diagnostics(ctx context.Context) (Diagnostics, error) {
	var accounts []snapAccount
	if err := c.do(ctx, http.MethodGet, "/accounts", c.userQuery(), nil, &accounts); err != nil {
		return Diagnostics{}, err
	}
	var connections []snapConnection
	if err := c.do(ctx, http.MethodGet, "/authorizations", c.userQuery(), nil, &connections); err != nil {
		return Diagnostics{}, err
	}
	out := Diagnostics{RawAccountCount: len(accounts), ConnectionCount: len(connections)}
	for _, acct := range accounts {
		out.Accounts = append(out.Accounts, AccountDiagnostic{
			ID:              acct.ID,
			Name:            acct.Name,
			InstitutionName: acct.InstitutionName,
			Category:        acct.AccountCategory,
			Status:          acct.Status,
			RawType:         acct.RawType,
			WillSync:        shouldSyncInvestmentAccount(acct.toDomain()),
		})
	}
	for _, conn := range connections {
		out.Connections = append(out.Connections, ConnectionDiagnostic{
			ID:     conn.ID,
			Name:   firstNonEmpty(conn.Name, conn.BrokerageName, conn.Type),
			Status: firstNonEmpty(conn.DisabledReason, conn.Status),
		})
	}
	return out, nil
}

func shouldSyncInvestmentAccount(acct domain.Account) bool {
	status := strings.ToUpper(acct.Status)
	if status == "CLOSED" || status == "ARCHIVED" {
		return false
	}
	category := strings.ToUpper(acct.Category)
	if category == "INVESTMENT" {
		return true
	}
	if category != "" {
		return false
	}
	rawType := strings.ToUpper(acct.RawType)
	if rawType == "" || rawType == "CASH" || rawType == "CRYPTO" {
		return false
	}
	return strings.Contains(strings.ToUpper(acct.InstitutionName), "WEALTHSIMPLE")
}

type Diagnostics struct {
	RawAccountCount int                    `json:"raw_account_count"`
	ConnectionCount int                    `json:"connection_count"`
	Accounts        []AccountDiagnostic    `json:"accounts"`
	Connections     []ConnectionDiagnostic `json:"connections"`
}

type AccountDiagnostic struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	InstitutionName string `json:"institution_name"`
	Category        string `json:"category"`
	Status          string `json:"status"`
	RawType         string `json:"raw_type"`
	WillSync        bool   `json:"will_sync"`
}

type ConnectionDiagnostic struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type snapConnection struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	BrokerageName  string `json:"brokerage_name"`
	Type           string `json:"type"`
	Status         string `json:"status"`
	DisabledReason string `json:"disabled_reason"`
}

func parseActivities(raw json.RawMessage, limit int) ([]snapActivity, bool, error) {
	var list []snapActivity
	if err := json.Unmarshal(raw, &list); err == nil {
		return list, len(list) == limit, nil
	}
	var page struct {
		Data       []snapActivity `json:"data"`
		Pagination struct {
			Offset int `json:"offset"`
			Limit  int `json:"limit"`
			Total  int `json:"total"`
		} `json:"pagination"`
	}
	if err := json.Unmarshal(raw, &page); err != nil {
		return nil, false, fmt.Errorf("decode account activities: %w", err)
	}
	pageLimit := page.Pagination.Limit
	if pageLimit <= 0 {
		pageLimit = limit
	}
	hasMore := page.Pagination.Total > 0 && page.Pagination.Offset+pageLimit < page.Pagination.Total
	return page.Data, hasMore, nil
}

func (c *Client) userQuery() url.Values {
	q := url.Values{}
	q.Set("userId", c.cfg.UserID)
	q.Set("userSecret", c.cfg.UserSecret)
	return q
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body any, out any) error {
	if c.cfg.ClientID == "" || c.cfg.ConsumerKey == "" {
		return fmt.Errorf("missing SnapTrade client ID or consumer key")
	}
	if query == nil {
		query = url.Values{}
	}
	query.Set("clientId", c.cfg.ClientID)
	query.Set("timestamp", strconv.FormatInt(time.Now().Unix(), 10))
	queryString := query.Encode()

	var bodyBytes []byte
	var signContent any
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		signContent = body
	}

	req, err := http.NewRequestWithContext(ctx, method, c.cfg.BaseURL+path+"?"+queryString, bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Signature", sign(path, queryString, c.cfg.ConsumerKey, signContent))

	resp, err := c.cfg.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("snaptrade %s %s returned HTTP %d: %s", method, path, resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	if out == nil {
		return nil
	}
	if len(respBody) == 0 {
		return nil
	}
	if err := json.Unmarshal(respBody, out); err != nil {
		return fmt.Errorf("decode SnapTrade response from %s: %w", path, err)
	}
	return nil
}

func IsPersonalKeyUserLimit(err error) bool {
	if err == nil {
		return false
	}
	message := err.Error()
	return strings.Contains(message, "Personal keys can only register one user") ||
		strings.Contains(message, `"code":"1012"`) ||
		strings.Contains(message, `"code":1012`)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func sign(path, queryString, consumerKey string, content any) string {
	payload := map[string]any{
		"content": content,
		"path":    "/api/v1" + path,
		"query":   queryString,
	}
	var b bytes.Buffer
	encoder := json.NewEncoder(&b)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(payload)
	message := strings.TrimSuffix(b.String(), "\n")
	h := hmac.New(sha256.New, []byte(consumerKey))
	_, _ = h.Write([]byte(message))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

type snapMoney struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

type snapAccount struct {
	ID                     string `json:"id"`
	BrokerageAuthorization string `json:"brokerage_authorization"`
	Name                   string `json:"name"`
	Number                 string `json:"number"`
	InstitutionName        string `json:"institution_name"`
	Status                 string `json:"status"`
	RawType                string `json:"raw_type"`
	AccountCategory        string `json:"account_category"`
	Balance                struct {
		Total snapMoney `json:"total"`
	} `json:"balance"`
}

func (a snapAccount) toDomain() domain.Account {
	return domain.Account{
		ID:              a.ID,
		Name:            a.Name,
		Number:          a.Number,
		InstitutionName: a.InstitutionName,
		Status:          a.Status,
		RawType:         a.RawType,
		Category:        a.AccountCategory,
		BalanceAmount:   a.Balance.Total.Amount,
		BalanceCurrency: a.Balance.Total.Currency,
	}
}

type snapCurrency struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type snapBalance struct {
	Currency    snapCurrency `json:"currency"`
	Cash        float64      `json:"cash"`
	BuyingPower float64      `json:"buying_power"`
}

func (b snapBalance) toDomain(accountID string) domain.Balance {
	return domain.Balance{
		AccountID:   accountID,
		Currency:    b.Currency.Code,
		Cash:        b.Cash,
		BuyingPower: b.BuyingPower,
	}
}

type snapPosition struct {
	Symbol struct {
		Symbol struct {
			Symbol      string       `json:"symbol"`
			RawSymbol   string       `json:"raw_symbol"`
			Description string       `json:"description"`
			Currency    snapCurrency `json:"currency"`
		} `json:"symbol"`
	} `json:"symbol"`
	Currency struct {
		Code string `json:"code"`
		Name string `json:"name"`
	} `json:"currency"`
	Units                float64 `json:"units"`
	Price                float64 `json:"price"`
	MarketValue          float64 `json:"market_value"`
	OpenPnL              float64 `json:"open_pnl"`
	AveragePurchasePrice float64 `json:"average_purchase_price"`
}

func (p snapPosition) toDomain(accountID string) domain.Holding {
	marketValue := p.MarketValue
	if marketValue == 0 {
		marketValue = p.Units * p.Price
	}
	currency := p.Currency.Code
	if currency == "" {
		currency = p.Symbol.Symbol.Currency.Code
	}
	return domain.Holding{
		AccountID:    accountID,
		Symbol:       p.Symbol.Symbol.Symbol,
		RawSymbol:    p.Symbol.Symbol.RawSymbol,
		Description:  p.Symbol.Symbol.Description,
		Currency:     currency,
		Units:        p.Units,
		Price:        p.Price,
		MarketValue:  marketValue,
		OpenPnL:      p.OpenPnL,
		AveragePrice: p.AveragePurchasePrice,
	}
}

type snapActivity struct {
	ID      string `json:"id"`
	Account struct {
		ID string `json:"id"`
	} `json:"account"`
	TradeDate      string        `json:"trade_date"`
	SettlementDate string        `json:"settlement_date"`
	Type           string        `json:"type"`
	Description    string        `json:"description"`
	Symbol         snapActSymbol `json:"symbol"`
	Units          float64       `json:"units"`
	Price          float64       `json:"price"`
	Amount         float64       `json:"amount"`
	Currency       snapCurrency  `json:"currency"`
}

type snapActSymbol struct {
	Symbol string `json:"symbol"`
}

func (a snapActivity) toDomain(fallbackAccountID string) domain.Activity {
	accountID := a.Account.ID
	if accountID == "" {
		accountID = fallbackAccountID
	}
	return domain.Activity{
		ID:          a.ID,
		AccountID:   accountID,
		TradeDate:   a.TradeDate,
		SettleDate:  a.SettlementDate,
		Type:        a.Type,
		Description: a.Description,
		Symbol:      a.Symbol.Symbol,
		Units:       a.Units,
		Price:       a.Price,
		Amount:      a.Amount,
		Currency:    a.Currency.Code,
	}
}
