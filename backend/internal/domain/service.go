package domain

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"finz/internal/clock"
	"finz/internal/models"
	"finz/internal/money"
	"finz/internal/store"
)

type Service struct {
	Store store.Store
}

func New(st store.Store) *Service { return &Service{Store: st} }

func (s *Service) Dashboard(ctx context.Context) (models.Dashboard, error) {
	settings, err := s.Store.GetSettings(ctx)
	if err != nil {
		return models.Dashboard{}, err
	}
	accounts, err := s.Store.ListAccounts(ctx)
	if err != nil {
		return models.Dashboard{}, err
	}
	var liquid int64
	for _, a := range accounts {
		if a.IncludeInSafeToSpend {
			liquid += a.BalanceMinor
		}
	}
	sts := liquid - settings.CurrentFloorMinor
	runway := PaydayRunway(clock.Today(), settings.PaydayDay, sts)
	month := clock.FormatMonth(clock.Today())
	spend, err := s.monthSpend(ctx, month)
	if err != nil {
		return models.Dashboard{}, err
	}
	dues, err := s.Store.ListCommitments(ctx, month)
	if err != nil {
		return models.Dashboard{}, err
	}
	upcoming := make([]models.Commitment, 0)
	todayDay := clock.Today().Day()
	for _, c := range dues {
		if c.Active && !c.PaidThisMonth && c.DueDay >= todayDay {
			upcoming = append(upcoming, c)
		}
	}
	recent, err := s.Store.ListTransactions(ctx, models.TransactionFilter{Limit: 8})
	if err != nil {
		return models.Dashboard{}, err
	}
	return models.Dashboard{
		AsOf:                clock.Now().Format(time.RFC3339),
		Timezone:            clock.Timezone,
		SafeToSpendMinor:    sts,
		CurrentFloorMinor:   settings.CurrentFloorMinor,
		LiquidIncludedMinor: liquid,
		PaydayDay:           settings.PaydayDay,
		PaydayRunway:        runway,
		MonthSpend:          spend,
		UpcomingDues:        upcoming,
		RecentTransactions:  recent,
	}, nil
}

func (s *Service) monthSpend(ctx context.Context, month string) (models.MonthSpend, error) {
	txns, err := s.Store.ListTransactions(ctx, models.TransactionFilter{Month: month})
	if err != nil {
		return models.MonthSpend{}, err
	}
	var income, expense int64
	for _, t := range txns {
		if CountsAsEarnedIncome(t) {
			income += t.AmountMinor
		} else if CountsAsSpend(t) {
			expense += -t.AmountMinor
		}
	}
	return models.MonthSpend{Month: month, IncomeMinor: income, ExpenseMinor: expense, NetMinor: income - expense}, nil
}

func PaydayRunway(today time.Time, paydayDay int, safeToSpend int64) models.PaydayRunway {
	if paydayDay < 1 {
		paydayDay = 30
	}
	today = today.In(clock.Location())
	today = clock.Date(today.Year(), today.Month(), today.Day())
	next := clock.ClampDay(today.Year(), today.Month(), paydayDay)
	if !next.After(today) {
		nm := today.AddDate(0, 1, 0)
		next = clock.ClampDay(nm.Year(), nm.Month(), paydayDay)
	}
	days := int(next.Sub(today).Hours() / 24)
	if days < 1 {
		days = 1
	}
	perDay := safeToSpend / int64(days)
	return models.PaydayRunway{DaysRemaining: days, PerDayMinor: perDay, NextPayday: clock.FormatDate(next)}
}

func (s *Service) Affordability(ctx context.Context, amount int64) (models.Affordability, error) {
	if amount < 0 {
		amount = -amount
	}
	dash, err := s.Dashboard(ctx)
	if err != nil {
		return models.Affordability{}, err
	}
	post := dash.SafeToSpendMinor - amount
	breaks := post < 0
	newPerDay := post / int64(dash.PaydayRunway.DaysRemaining)
	verdict := "safe"
	if breaks {
		verdict = "breaks_floor"
	} else if dash.SafeToSpendMinor > 0 && post*2 < dash.SafeToSpendMinor {
		verdict = "tight"
	} else if dash.PaydayRunway.PerDayMinor > 0 && newPerDay*2 < dash.PaydayRunway.PerDayMinor {
		verdict = "tight"
	}
	return models.Affordability{
		AmountMinor:                  amount,
		SafeToSpendMinor:             dash.SafeToSpendMinor,
		PostPurchaseSafeToSpendMinor: post,
		BreaksFloor:                  breaks,
		DaysRemaining:                dash.PaydayRunway.DaysRemaining,
		CurrentPerDayMinor:           dash.PaydayRunway.PerDayMinor,
		NewPerDayMinor:               newPerDay,
		Verdict:                      verdict,
	}, nil
}

func NormalizeTxnAmount(amount int64, typ models.TxnType) int64 {
	switch typ {
	case models.TxnExpense:
		if amount > 0 {
			return -amount
		}
	case models.TxnIncome:
		if amount < 0 {
			return -amount
		}
	}
	return amount
}

func (s *Service) ApplyTransaction(ctx context.Context, t models.Transaction, isNew bool, previous *models.Transaction) (models.Transaction, error) {
	t.AmountMinor = NormalizeTxnAmount(t.AmountMinor, t.Type)
	if t.OccurredOn == "" {
		t.OccurredOn = clock.FormatDate(clock.Today())
	}
	if t.Category == "" {
		t.Category = "Uncategorized"
	}
	acct, err := s.Store.GetAccount(ctx, t.AccountID)
	if err != nil {
		return t, fmt.Errorf("account: %w", err)
	}
	if isNew {
		if t.ClientID != "" {
			if existing, err := s.Store.GetTransactionByClientID(ctx, t.ClientID); err == nil {
				return existing, nil
			} else if !store.IsNotFound(err) {
				return t, err
			}
		}
		created, err := s.Store.CreateTransaction(ctx, t)
		if err != nil {
			if t.ClientID != "" {
				if existing, lookupErr := s.Store.GetTransactionByClientID(ctx, t.ClientID); lookupErr == nil {
					return existing, nil
				}
			}
			return t, err
		}
		if err := s.Store.SetAccountBalance(ctx, acct.ID, acct.BalanceMinor+created.AmountMinor); err != nil {
			return created, err
		}
		return created, nil
	}
	if previous != nil {
		if previous.AccountID == t.AccountID {
			acct.BalanceMinor = acct.BalanceMinor - previous.AmountMinor + t.AmountMinor
			if err := s.Store.SetAccountBalance(ctx, acct.ID, acct.BalanceMinor); err != nil {
				return t, err
			}
		} else {
			old, err := s.Store.GetAccount(ctx, previous.AccountID)
			if err != nil {
				return t, err
			}
			if err := s.Store.SetAccountBalance(ctx, old.ID, old.BalanceMinor-previous.AmountMinor); err != nil {
				return t, err
			}
			if err := s.Store.SetAccountBalance(ctx, acct.ID, acct.BalanceMinor+t.AmountMinor); err != nil {
				return t, err
			}
		}
	}
	return s.Store.UpdateTransaction(ctx, t)
}

func (s *Service) DeleteTransaction(ctx context.Context, id string) error {
	prev, err := s.Store.GetTransaction(ctx, id)
	if err != nil {
		return err
	}
	acct, err := s.Store.GetAccount(ctx, prev.AccountID)
	if err != nil {
		return err
	}
	if err := s.Store.SetAccountBalance(ctx, acct.ID, acct.BalanceMinor-prev.AmountMinor); err != nil {
		return err
	}
	return s.Store.DeleteTransaction(ctx, id)
}

func (s *Service) RecordFloorChange(ctx context.Context, in models.FloorChangeInput) (models.FloorChange, error) {
	settings, err := s.Store.GetSettings(ctx)
	if err != nil {
		return models.FloorChange{}, err
	}
	date := in.Date
	if date == "" {
		date = clock.FormatDate(clock.Today())
	}
	change := models.FloorChange{
		Date:                date,
		PreviousAmountMinor: settings.CurrentFloorMinor,
		NewAmountMinor:      in.NewAmountMinor,
		Reason:              in.Reason,
	}
	created, err := s.Store.CreateFloorChange(ctx, change)
	if err != nil {
		return created, err
	}
	_, err = s.Store.UpdateSettings(ctx, nil, &in.NewAmountMinor)
	return created, err
}

type CheckinBalanceInput struct {
	AccountID            string `json:"account_id"`
	ReportedBalanceMinor int64  `json:"reported_balance_minor"`
}

func (s *Service) PreviewCheckin(ctx context.Context, balances []CheckinBalanceInput, floor *models.FloorChangeInput) (models.CheckinPreview, error) {
	preview := models.CheckinPreview{Accounts: []models.CheckinAccountPreview{}, FloorChange: floor}
	for _, b := range balances {
		acct, err := s.Store.GetAccount(ctx, b.AccountID)
		if err != nil {
			return preview, fmt.Errorf("account %s: %w", b.AccountID, err)
		}
		prevBal := acct.BalanceMinor
		since := "0000-01-01"
		sinceTime := ""
		hasBaseline := false
		if chk, bal, err := s.Store.LatestCheckinForAccount(ctx, acct.ID); err != nil {
			return preview, err
		} else if chk != nil && bal != nil {
			hasBaseline = true
			prevBal = bal.ReportedBalanceMinor
			sinceTime = chk.CheckedAt
			if t, err := time.Parse(time.RFC3339Nano, chk.CheckedAt); err == nil {
				since = clock.FormatDate(t)
			} else if t, err := time.Parse(time.RFC3339, chk.CheckedAt); err == nil {
				since = clock.FormatDate(t)
			} else if len(chk.CheckedAt) >= 10 {
				since = chk.CheckedAt[:10]
			}
		}
		var spend, income, net int64
		if hasBaseline {
			spend, income, net, err = s.Store.SumTransactionsSince(ctx, acct.ID, since, sinceTime)
			if err != nil {
				return preview, err
			}
		}
		drop := prevBal - b.ReportedBalanceMinor
		expected := prevBal + net
		unaccounted := b.ReportedBalanceMinor - expected
		item := models.CheckinAccountPreview{
			AccountID:            acct.ID,
			AccountName:          acct.Name,
			PreviousBalanceMinor: prevBal,
			ReportedBalanceMinor: b.ReportedBalanceMinor,
			DropMinor:            drop,
			LoggedSpendMinor:     spend,
			LoggedIncomeMinor:    income,
			UnaccountedMinor:     unaccounted,
		}
		if unaccounted != 0 {
			typ := "adjustment"
			note := "Bank check-in miscellaneous / unaccounted"
			item.SuggestedAdjustment = &models.SuggestedAdjustment{
				AmountMinor: unaccounted,
				Type:        typ,
				Category:    "Miscellaneous / Unaccounted",
				Note:        note,
			}
		}
		preview.Accounts = append(preview.Accounts, item)
		preview.TotalUnaccountedMinor += unaccounted
	}
	return preview, nil
}

func (s *Service) CommitCheckin(ctx context.Context, balances []CheckinBalanceInput, floor *models.FloorChangeInput, notes string) (models.CheckinCommitResult, error) {
	preview, err := s.PreviewCheckin(ctx, balances, floor)
	if err != nil {
		return models.CheckinCommitResult{}, err
	}
	result := models.CheckinCommitResult{Preview: preview, Adjustments: []models.Transaction{}}
	today := clock.FormatDate(clock.Today())
	for _, item := range preview.Accounts {
		if item.SuggestedAdjustment != nil {
			txn := models.Transaction{
				AccountID:   item.AccountID,
				AmountMinor: item.SuggestedAdjustment.AmountMinor,
				Type:        models.TxnAdjustment,
				Category:    item.SuggestedAdjustment.Category,
				Note:        item.SuggestedAdjustment.Note,
				OccurredOn:  today,
			}
			created, err := s.Store.CreateTransaction(ctx, txn)
			if err != nil {
				return result, err
			}
			result.Adjustments = append(result.Adjustments, created)
		}
		if err := s.Store.SetAccountBalance(ctx, item.AccountID, item.ReportedBalanceMinor); err != nil {
			return result, err
		}
	}
	chk := models.Checkin{Notes: notes, CheckedAt: clock.Now().Format(time.RFC3339Nano)}
	for _, b := range balances {
		chk.Balances = append(chk.Balances, models.CheckinBalance{AccountID: b.AccountID, ReportedBalanceMinor: b.ReportedBalanceMinor})
	}
	created, err := s.Store.CreateCheckin(ctx, chk)
	if err != nil {
		return result, err
	}
	result.Checkin = created
	if floor != nil {
		fc, err := s.RecordFloorChange(ctx, *floor)
		if err != nil {
			return result, err
		}
		result.FloorChange = &fc
	}
	return result, nil
}

func (s *Service) ListDeposits(ctx context.Context) ([]models.Deposit, error) {
	items, err := s.Store.ListDeposits(ctx)
	if err != nil {
		return nil, err
	}
	now := clock.Today()
	for i := range items {
		items[i] = EnrichDeposit(items[i], now)
	}
	return items, nil
}

func (s *Service) GetDeposit(ctx context.Context, id string) (models.Deposit, error) {
	d, err := s.Store.GetDeposit(ctx, id)
	if err != nil {
		return d, err
	}
	return EnrichDeposit(d, clock.Today()), nil
}

func (s *Service) CloseDeposit(ctx context.Context, id, closedOn string, closedValue *int64, creditAccountID string) (models.Deposit, error) {
	d, err := s.GetDeposit(ctx, id)
	if err != nil {
		return d, err
	}
	if d.Status == "closed" {
		return d, nil
	}
	if closedOn == "" {
		closedOn = clock.FormatDate(clock.Today())
	}
	value := d.AccruedValueMinor
	if closedValue != nil {
		value = *closedValue
	}
	d.Status = "closed"
	d.ClosedOn = closedOn
	d.ClosedValueMinor = &value
	if _, err := s.Store.UpdateDeposit(ctx, d); err != nil {
		return d, err
	}
	if creditAccountID != "" && value != 0 {
		principal := depositPrincipalMinor(d)
		if principal < 0 {
			principal = 0
		}
		if principal > value {
			principal = value
		}
		interest := value - principal
		note := d.Institution + " " + string(d.Type) + " closed"
		if principal > 0 {
			if _, err := s.ApplyTransaction(ctx, models.Transaction{
				AccountID:   creditAccountID,
				AmountMinor: principal,
				Type:        models.TxnTransfer,
				Category:    "Deposit principal",
				Note:        note,
				OccurredOn:  closedOn,
				ClientID:    "deposit-close-" + d.ID,
			}, true, nil); err != nil {
				return d, err
			}
		}
		if interest > 0 {
			if _, err := s.ApplyTransaction(ctx, models.Transaction{
				AccountID:   creditAccountID,
				AmountMinor: interest,
				Type:        models.TxnIncome,
				Category:    "Deposit interest",
				Note:        d.Institution + " interest",
				OccurredOn:  closedOn,
				ClientID:    "deposit-interest-" + d.ID,
			}, true, nil); err != nil {
				return d, err
			}
		}
	}
	return s.GetDeposit(ctx, id)
}

func (s *Service) ContributeGoal(ctx context.Context, id string, amountMinor int64) (models.SavingsGoal, error) {
	if amountMinor == 0 {
		return models.SavingsGoal{}, fmt.Errorf("amount_minor must be non-zero")
	}
	return s.Store.ContributeSavingsGoal(ctx, id, amountMinor)
}

func holdingValue(h models.Holding, fxMicros int64) models.Holding {
	price := h.AvgBuyPriceMinor
	if h.LatestPriceMinor != nil {
		price = *h.LatestPriceMinor
	}
	mv := int64(math.Round(h.Quantity * float64(price)))
	cost := int64(math.Round(h.Quantity * float64(h.AvgBuyPriceMinor)))
	h.MarketValueMinor = mv
	h.CostBasisMinor = cost
	h.PnLMinor = mv - cost
	if strings.EqualFold(h.Currency, "USD") {
		h.MarketValueINRMinor = money.ConvertUSDToINR(mv, fxMicros)
		h.PnLINRMinor = money.ConvertUSDToINR(h.PnLMinor, fxMicros)
	} else {
		h.MarketValueINRMinor = mv
		h.PnLINRMinor = h.PnLMinor
	}
	return h
}

func (s *Service) ListHoldings(ctx context.Context) ([]models.Holding, error) {
	fx, err := s.Store.GetFXRate(ctx, "USDINR")
	if err != nil && !store.IsNotFound(err) {
		return nil, err
	}
	items, err := s.Store.ListHoldings(ctx)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i] = holdingValue(items[i], fx.RateMicros)
	}
	return items, nil
}

func (s *Service) GetHolding(ctx context.Context, id string) (models.Holding, error) {
	fx, _ := s.Store.GetFXRate(ctx, "USDINR")
	h, err := s.Store.GetHolding(ctx, id)
	if err != nil {
		return h, err
	}
	return holdingValue(h, fx.RateMicros), nil
}

func (s *Service) NetWorth(ctx context.Context) (models.NetWorth, error) {
	accounts, err := s.Store.ListAccounts(ctx)
	if err != nil {
		return models.NetWorth{}, err
	}
	deposits, err := s.ListDeposits(ctx)
	if err != nil {
		return models.NetWorth{}, err
	}
	holdings, err := s.ListHoldings(ctx)
	if err != nil {
		return models.NetWorth{}, err
	}
	fx, _ := s.Store.GetFXRate(ctx, "USDINR")
	nw := models.NetWorth{
		AsOf:           clock.Now().Format(time.RFC3339),
		FXUSDINRMicros: fx.RateMicros,
		Breakdown: models.NetWorthBreakdown{
			Banks:        []models.Account{},
			Cash:         []models.Account{},
			Cards:        []models.Account{},
			Deposits:     deposits,
			IndianStocks: []models.Holding{},
			USStocks:     []models.Holding{},
			Brokerages:   []models.Account{},
		},
	}
	for _, a := range accounts {
		switch a.Type {
		case models.AccountBank:
			nw.BanksMinor += a.BalanceMinor
			nw.Breakdown.Banks = append(nw.Breakdown.Banks, a)
		case models.AccountCash:
			nw.CashMinor += a.BalanceMinor
			nw.Breakdown.Cash = append(nw.Breakdown.Cash, a)
		case models.AccountCreditCard:
			// Card balances are stored as amount owed (positive liability) or negative.
			owed := a.BalanceMinor
			if owed < 0 {
				owed = -owed
			}
			nw.LiabilitiesMinor += owed
			nw.Breakdown.Cards = append(nw.Breakdown.Cards, a)
		case models.AccountBrokerage:
			nw.Breakdown.Brokerages = append(nw.Breakdown.Brokerages, a)
		}
	}
	openDeposits := make([]models.Deposit, 0, len(deposits))
	for _, d := range deposits {
		if d.Status == "closed" {
			continue
		}
		nw.DepositsMinor += d.AccruedValueMinor
		openDeposits = append(openDeposits, d)
	}
	nw.Breakdown.Deposits = openDeposits
	for _, h := range holdings {
		if h.Market == "US" || strings.EqualFold(h.Currency, "USD") {
			nw.USStocksINRMinor += h.MarketValueINRMinor
			nw.Breakdown.USStocks = append(nw.Breakdown.USStocks, h)
		} else {
			nw.IndianStocksMinor += h.MarketValueINRMinor
			nw.Breakdown.IndianStocks = append(nw.Breakdown.IndianStocks, h)
		}
	}
	commitments, err := s.Store.ListCommitments(ctx, "")
	if err != nil {
		return nw, err
	}
	for _, c := range commitments {
		if c.Active && c.Kind == models.CommitmentEMI && c.RemainingInstallments != nil {
			nw.LiabilitiesMinor += c.AmountMinor * int64(*c.RemainingInstallments)
		}
	}
	nw.TotalAssetsMinor = nw.BanksMinor + nw.CashMinor + nw.DepositsMinor + nw.IndianStocksMinor + nw.USStocksINRMinor
	nw.NetWorthMinor = nw.TotalAssetsMinor - nw.LiabilitiesMinor
	return nw, nil
}

func (s *Service) PortfolioBreakdown(ctx context.Context) (models.PortfolioBreakdown, error) {
	holdings, err := s.ListHoldings(ctx)
	if err != nil {
		return models.PortfolioBreakdown{}, err
	}
	fx, _ := s.Store.GetFXRate(ctx, "USDINR")
	out := models.PortfolioBreakdown{
		AsOf:           clock.Now().Format(time.RFC3339),
		FXUSDINRMicros: fx.RateMicros,
		ByBroker:       []models.PortfolioBrokerGroup{},
		Indian:         models.PortfolioMarketGroup{Market: "IN", Holdings: []models.Holding{}},
		US:             models.PortfolioMarketGroup{Market: "US", Holdings: []models.Holding{}},
	}
	groups := map[string]*models.PortfolioBrokerGroup{}
	order := []string{}
	for _, h := range holdings {
		g, ok := groups[h.Broker]
		if !ok {
			groups[h.Broker] = &models.PortfolioBrokerGroup{Broker: h.Broker, Holdings: []models.Holding{}}
			g = groups[h.Broker]
			order = append(order, h.Broker)
		}
		g.Holdings = append(g.Holdings, h)
		g.ValueINRMinor += h.MarketValueINRMinor
		g.PnLINRMinor += h.PnLINRMinor
		if strings.EqualFold(h.Currency, "USD") {
			g.ValueUSDMinor += h.MarketValueMinor
			g.PnLUSDMinor += h.PnLMinor
			out.US.Holdings = append(out.US.Holdings, h)
			out.US.ValueINRMinor += h.MarketValueINRMinor
			out.US.ValueUSDMinor += h.MarketValueMinor
			out.US.PnLINRMinor += h.PnLINRMinor
			out.US.PnLUSDMinor += h.PnLMinor
			out.TotalUSDMinor += h.MarketValueMinor
			out.PnLUSDMinor += h.PnLMinor
		} else {
			out.Indian.Holdings = append(out.Indian.Holdings, h)
			out.Indian.ValueINRMinor += h.MarketValueINRMinor
			out.Indian.PnLINRMinor += h.PnLINRMinor
		}
		out.TotalINRMinor += h.MarketValueINRMinor
		out.PnLINRMinor += h.PnLINRMinor
	}
	for _, name := range order {
		out.ByBroker = append(out.ByBroker, *groups[name])
	}
	return out, nil
}

func DefaultIncludeSafeToSpend(t models.AccountType) bool {
	switch t {
	case models.AccountCreditCard, models.AccountBrokerage:
		return false
	default:
		return true
	}
}
