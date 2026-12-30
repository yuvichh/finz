package models

type AccountType string

const (
	AccountBank       AccountType = "bank"
	AccountCash       AccountType = "cash"
	AccountCreditCard AccountType = "credit_card"
	AccountBrokerage  AccountType = "brokerage"
)

type TxnType string

const (
	TxnExpense    TxnType = "expense"
	TxnIncome     TxnType = "income"
	TxnTransfer   TxnType = "transfer"
	TxnAdjustment TxnType = "adjustment"
)

type Account struct {
	ID                   string      `json:"id"`
	Name                 string      `json:"name"`
	Type                 AccountType `json:"type"`
	Institution          string      `json:"institution,omitempty"`
	Currency             string      `json:"currency"`
	BalanceMinor         int64       `json:"balance_minor"`
	IncludeInSafeToSpend bool        `json:"include_in_safe_to_spend"`
	StatementDay         *int        `json:"statement_day,omitempty"`
	DueDay               *int        `json:"due_day,omitempty"`
	Notes                string      `json:"notes,omitempty"`
	CreatedAt            string      `json:"created_at"`
	UpdatedAt            string      `json:"updated_at"`
}

type Transaction struct {
	ID          string  `json:"id"`
	AccountID   string  `json:"account_id"`
	AmountMinor int64   `json:"amount_minor"`
	Type        TxnType `json:"type"`
	Category    string  `json:"category"`
	Note        string  `json:"note,omitempty"`
	OccurredOn  string  `json:"occurred_on"`
	ClientID    string  `json:"client_id,omitempty"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

type FloorChange struct {
	ID                  string `json:"id"`
	Date                string `json:"date"`
	PreviousAmountMinor int64  `json:"previous_amount_minor"`
	NewAmountMinor      int64  `json:"new_amount_minor"`
	Reason              string `json:"reason"`
	CreatedAt           string `json:"created_at"`
}

type Checkin struct {
	ID        string           `json:"id"`
	CheckedAt string           `json:"checked_at"`
	Notes     string           `json:"notes,omitempty"`
	Balances  []CheckinBalance `json:"balances,omitempty"`
}

type CheckinBalance struct {
	AccountID            string `json:"account_id"`
	ReportedBalanceMinor int64  `json:"reported_balance_minor"`
}

type CommitmentKind string

const (
	CommitmentBill CommitmentKind = "bill"
	CommitmentEMI  CommitmentKind = "emi"
)

type Commitment struct {
	ID                    string         `json:"id"`
	Name                  string         `json:"name"`
	Kind                  CommitmentKind `json:"kind"`
	AmountMinor           int64          `json:"amount_minor"`
	DueDay                int            `json:"due_day"`
	RemainingInstallments *int           `json:"remaining_installments,omitempty"`
	AccountID             string         `json:"account_id,omitempty"`
	Category              string         `json:"category,omitempty"`
	Active                bool           `json:"active"`
	PaidThisMonth         bool           `json:"paid_this_month"`
	CreatedAt             string         `json:"created_at"`
	UpdatedAt             string         `json:"updated_at"`
}

type SavingsGoal struct {
	ID                       string `json:"id"`
	Name                     string `json:"name"`
	TargetAmountMinor        int64  `json:"target_amount_minor"`
	CurrentSavedMinor        int64  `json:"current_saved_minor"`
	TargetDate               string `json:"target_date,omitempty"`
	MonthlyContributionMinor int64  `json:"monthly_contribution_minor"`
	CreatedAt                string `json:"created_at"`
	UpdatedAt                string `json:"updated_at"`
}

type DepositType string

const (
	DepositFD DepositType = "fd"
	DepositRD DepositType = "rd"
)

type Deposit struct {
	ID                      string      `json:"id"`
	Institution             string      `json:"institution"`
	Type                    DepositType `json:"type"`
	PrincipalMinor          int64       `json:"principal_minor"`
	MonthlyInstallmentMinor int64       `json:"monthly_installment_minor"`
	AnnualRateBps           int         `json:"annual_rate_bps"`
	CompoundingPerYear      int         `json:"compounding_per_year"`
	StartDate               string      `json:"start_date"`
	MaturityDate            string      `json:"maturity_date"`
	Currency                string      `json:"currency"`
	Status                  string      `json:"status"`
	ClosedOn                string      `json:"closed_on,omitempty"`
	ClosedValueMinor        *int64      `json:"closed_value_minor,omitempty"`
	AccruedValueMinor       int64       `json:"accrued_value_minor"`
	MaturityValueMinor      int64       `json:"maturity_value_minor"`
	CreatedAt               string      `json:"created_at"`
	UpdatedAt               string      `json:"updated_at"`
}

type Holding struct {
	ID                  string  `json:"id"`
	Broker              string  `json:"broker"`
	Symbol              string  `json:"symbol"`
	Market              string  `json:"market"`
	Quantity            float64 `json:"quantity"`
	AvgBuyPriceMinor    int64   `json:"avg_buy_price_minor"`
	Currency            string  `json:"currency"`
	LatestPriceMinor    *int64  `json:"latest_price_minor,omitempty"`
	MarketValueMinor    int64   `json:"market_value_minor"`
	MarketValueINRMinor int64   `json:"market_value_inr_minor"`
	CostBasisMinor      int64   `json:"cost_basis_minor"`
	PnLMinor            int64   `json:"pnl_minor"`
	PnLINRMinor         int64   `json:"pnl_inr_minor"`
	CreatedAt           string  `json:"created_at"`
	UpdatedAt           string  `json:"updated_at"`
}

type FXRate struct {
	Pair       string `json:"pair"`
	RateMicros int64  `json:"rate_micros"`
	AsOf       string `json:"as_of"`
}

type Settings struct {
	PaydayDay         int    `json:"payday_day"`
	Timezone          string `json:"timezone"`
	CurrentFloorMinor int64  `json:"current_floor_minor"`
}

type PaydayRunway struct {
	DaysRemaining int    `json:"days_remaining"`
	PerDayMinor   int64  `json:"per_day_minor"`
	NextPayday    string `json:"next_payday"`
}

type MonthSpend struct {
	Month        string `json:"month"`
	IncomeMinor  int64  `json:"income_minor"`
	ExpenseMinor int64  `json:"expense_minor"`
	NetMinor     int64  `json:"net_minor"`
}

type Dashboard struct {
	AsOf                string        `json:"as_of"`
	Timezone            string        `json:"timezone"`
	SafeToSpendMinor    int64         `json:"safe_to_spend_minor"`
	CurrentFloorMinor   int64         `json:"current_floor_minor"`
	LiquidIncludedMinor int64         `json:"liquid_included_minor"`
	PaydayDay           int           `json:"payday_day"`
	PaydayRunway        PaydayRunway  `json:"payday_runway"`
	MonthSpend          MonthSpend    `json:"month_spend"`
	UpcomingDues        []Commitment  `json:"upcoming_dues"`
	RecentTransactions  []Transaction `json:"recent_transactions"`
}

type Affordability struct {
	AmountMinor                  int64  `json:"amount_minor"`
	SafeToSpendMinor             int64  `json:"safe_to_spend_minor"`
	PostPurchaseSafeToSpendMinor int64  `json:"post_purchase_safe_to_spend_minor"`
	BreaksFloor                  bool   `json:"breaks_floor"`
	DaysRemaining                int    `json:"days_remaining"`
	CurrentPerDayMinor           int64  `json:"current_per_day_minor"`
	NewPerDayMinor               int64  `json:"new_per_day_minor"`
	Verdict                      string `json:"verdict"`
}

type CheckinAccountPreview struct {
	AccountID            string               `json:"account_id"`
	AccountName          string               `json:"account_name"`
	PreviousBalanceMinor int64                `json:"previous_balance_minor"`
	ReportedBalanceMinor int64                `json:"reported_balance_minor"`
	DropMinor            int64                `json:"drop_minor"`
	LoggedSpendMinor     int64                `json:"logged_spend_minor"`
	LoggedIncomeMinor    int64                `json:"logged_income_minor"`
	UnaccountedMinor     int64                `json:"unaccounted_minor"`
	SuggestedAdjustment  *SuggestedAdjustment `json:"suggested_adjustment"`
}

type SuggestedAdjustment struct {
	AmountMinor int64  `json:"amount_minor"`
	Type        string `json:"type"`
	Category    string `json:"category"`
	Note        string `json:"note"`
}

type FloorChangeInput struct {
	NewAmountMinor int64  `json:"new_amount_minor"`
	Reason         string `json:"reason"`
	Date           string `json:"date,omitempty"`
}

type CheckinPreview struct {
	Accounts              []CheckinAccountPreview `json:"accounts"`
	TotalUnaccountedMinor int64                   `json:"total_unaccounted_minor"`
	FloorChange           *FloorChangeInput       `json:"floor_change,omitempty"`
}

type CheckinCommitResult struct {
	Checkin     Checkin        `json:"checkin"`
	Preview     CheckinPreview `json:"preview"`
	Adjustments []Transaction  `json:"adjustments"`
	FloorChange *FloorChange   `json:"floor_change,omitempty"`
}

type NetWorth struct {
	AsOf              string            `json:"as_of"`
	FXUSDINRMicros    int64             `json:"fx_usdinr_micros"`
	BanksMinor        int64             `json:"banks_minor"`
	CashMinor         int64             `json:"cash_minor"`
	DepositsMinor     int64             `json:"deposits_minor"`
	IndianStocksMinor int64             `json:"indian_stocks_minor"`
	USStocksINRMinor  int64             `json:"us_stocks_inr_minor"`
	LiabilitiesMinor  int64             `json:"liabilities_minor"`
	TotalAssetsMinor  int64             `json:"total_assets_minor"`
	NetWorthMinor     int64             `json:"net_worth_minor"`
	Breakdown         NetWorthBreakdown `json:"breakdown"`
}

type NetWorthBreakdown struct {
	Banks        []Account `json:"banks"`
	Cash         []Account `json:"cash"`
	Cards        []Account `json:"cards"`
	Deposits     []Deposit `json:"deposits"`
	IndianStocks []Holding `json:"indian_stocks"`
	USStocks     []Holding `json:"us_stocks"`
	Brokerages   []Account `json:"brokerages"`
}

type TransactionFilter struct {
	Month     string
	AccountID string
	Category  string
	Type      string
	Query     string
	Limit     int
}

type PortfolioBreakdown struct {
	AsOf           string                 `json:"as_of"`
	FXUSDINRMicros int64                  `json:"fx_usdinr_micros"`
	ByBroker       []PortfolioBrokerGroup `json:"by_broker"`
	Indian         PortfolioMarketGroup   `json:"indian"`
	US             PortfolioMarketGroup   `json:"us"`
	TotalINRMinor  int64                  `json:"total_inr_minor"`
	TotalUSDMinor  int64                  `json:"total_usd_minor"`
	PnLINRMinor    int64                  `json:"pnl_inr_minor"`
	PnLUSDMinor    int64                  `json:"pnl_usd_minor"`
}

type PortfolioBrokerGroup struct {
	Broker        string    `json:"broker"`
	Holdings      []Holding `json:"holdings"`
	ValueINRMinor int64     `json:"value_inr_minor"`
	ValueUSDMinor int64     `json:"value_usd_minor"`
	PnLINRMinor   int64     `json:"pnl_inr_minor"`
	PnLUSDMinor   int64     `json:"pnl_usd_minor"`
}

type PortfolioMarketGroup struct {
	Market        string    `json:"market"`
	Holdings      []Holding `json:"holdings"`
	ValueINRMinor int64     `json:"value_inr_minor"`
	ValueUSDMinor int64     `json:"value_usd_minor"`
	PnLINRMinor   int64     `json:"pnl_inr_minor"`
	PnLUSDMinor   int64     `json:"pnl_usd_minor"`
}
