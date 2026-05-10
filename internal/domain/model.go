package domain

type Account struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Number          string  `json:"number,omitempty"`
	InstitutionName string  `json:"institution_name"`
	Status          string  `json:"status,omitempty"`
	RawType         string  `json:"raw_type,omitempty"`
	Category        string  `json:"category"`
	BalanceAmount   float64 `json:"balance_amount"`
	BalanceCurrency string  `json:"balance_currency"`
}

type Balance struct {
	AccountID   string  `json:"account_id"`
	Currency    string  `json:"currency"`
	Cash        float64 `json:"cash"`
	BuyingPower float64 `json:"buying_power"`
}

type Holding struct {
	AccountID    string  `json:"account_id"`
	Symbol       string  `json:"symbol"`
	RawSymbol    string  `json:"raw_symbol,omitempty"`
	Description  string  `json:"description,omitempty"`
	Currency     string  `json:"currency"`
	Units        float64 `json:"units"`
	Price        float64 `json:"price"`
	MarketValue  float64 `json:"market_value"`
	OpenPnL      float64 `json:"open_pnl,omitempty"`
	AveragePrice float64 `json:"average_price,omitempty"`
}

type Activity struct {
	ID          string  `json:"id"`
	AccountID   string  `json:"account_id"`
	TradeDate   string  `json:"trade_date"`
	SettleDate  string  `json:"settlement_date,omitempty"`
	Type        string  `json:"type"`
	Description string  `json:"description,omitempty"`
	Symbol      string  `json:"symbol,omitempty"`
	Units       float64 `json:"units,omitempty"`
	Price       float64 `json:"price,omitempty"`
	Amount      float64 `json:"amount,omitempty"`
	Currency    string  `json:"currency,omitempty"`
}

type SyncData struct {
	Accounts   []Account  `json:"accounts"`
	Balances   []Balance  `json:"balances"`
	Holdings   []Holding  `json:"holdings"`
	Activities []Activity `json:"activities"`
}

type SearchResult struct {
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	Subtitle  string `json:"subtitle,omitempty"`
	AccountID string `json:"account_id,omitempty"`
	Date      string `json:"date,omitempty"`
}

type Snapshot struct {
	AccountCount    int                `json:"account_count"`
	HoldingCount    int                `json:"holding_count"`
	ActivityCount   int                `json:"activity_count"`
	TotalByCurrency map[string]float64 `json:"total_by_currency"`
	TopHoldings     []Holding          `json:"top_holdings"`
	RecentActivity  []Activity         `json:"recent_activity"`
}
