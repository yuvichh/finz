package domain

import (
	"context"
	"testing"
	"time"

	"finz/internal/clock"
	"finz/internal/models"
	"finz/internal/store"
)

func testService(t *testing.T) (*Service, store.Store) {
	t.Helper()
	st := store.OpenForTest(t)
	t.Cleanup(func() { _ = st.Close() })
	return New(st), st
}

func TestSafeToSpendExcludesLockedMoney(t *testing.T) {
	svc, st := testService(t)
	ctx := context.Background()
	if _, err := st.CreateAccount(ctx, models.Account{Name: "SBI", Type: models.AccountBank, Currency: "INR", BalanceMinor: 100_000_00, IncludeInSafeToSpend: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateAccount(ctx, models.Account{Name: "Card", Type: models.AccountCreditCard, Currency: "INR", BalanceMinor: 20_000_00, IncludeInSafeToSpend: false}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateAccount(ctx, models.Account{Name: "Zerodha", Type: models.AccountBrokerage, Currency: "INR", BalanceMinor: 50_000_00, IncludeInSafeToSpend: false}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RecordFloorChange(ctx, models.FloorChangeInput{NewAmountMinor: 40_000_00, Reason: "buffer"}); err != nil {
		t.Fatal(err)
	}
	dash, err := svc.Dashboard(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if dash.SafeToSpendMinor != 60_000_00 {
		t.Fatalf("safe to spend = %d, want %d", dash.SafeToSpendMinor, 60_000_00)
	}
	if dash.CurrentFloorMinor != 40_000_00 {
		t.Fatalf("floor = %d", dash.CurrentFloorMinor)
	}
}

func TestFloorChangeIsNotIncome(t *testing.T) {
	svc, st := testService(t)
	ctx := context.Background()
	if _, err := svc.RecordFloorChange(ctx, models.FloorChangeInput{NewAmountMinor: 10_000_00, Reason: "raise floor"}); err != nil {
		t.Fatal(err)
	}
	txns, err := st.ListTransactions(ctx, models.TransactionFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(txns) != 0 {
		t.Fatalf("floor change created transactions: %+v", txns)
	}
	hist, err := st.ListFloorChanges(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 1 || hist[0].NewAmountMinor != 10_000_00 {
		t.Fatalf("history = %+v", hist)
	}
}

func TestCheckinDoesNotDoubleCountLoggedSpends(t *testing.T) {
	svc, st := testService(t)
	ctx := context.Background()
	acct, err := st.CreateAccount(ctx, models.Account{Name: "SBI", Type: models.AccountBank, Currency: "INR", BalanceMinor: 10_000_00, IncludeInSafeToSpend: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CommitCheckin(ctx, []CheckinBalanceInput{{AccountID: acct.ID, ReportedBalanceMinor: 10_000_00}}, nil, "baseline"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ApplyTransaction(ctx, models.Transaction{AccountID: acct.ID, AmountMinor: 1_500_00, Type: models.TxnExpense, Category: "Food", OccurredOn: clock.FormatDate(clock.Today())}, true, nil); err != nil {
		t.Fatal(err)
	}
	preview, err := svc.PreviewCheckin(ctx, []CheckinBalanceInput{{AccountID: acct.ID, ReportedBalanceMinor: 8_000_00}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Accounts) != 1 {
		t.Fatalf("preview accounts = %d", len(preview.Accounts))
	}
	item := preview.Accounts[0]
	if item.DropMinor != 2_000_00 {
		t.Fatalf("drop = %d", item.DropMinor)
	}
	if item.LoggedSpendMinor != 1_500_00 {
		t.Fatalf("logged spend = %d", item.LoggedSpendMinor)
	}
	if item.UnaccountedMinor != -500_00 {
		t.Fatalf("unaccounted = %d, want -50000", item.UnaccountedMinor)
	}
	if item.SuggestedAdjustment == nil || item.SuggestedAdjustment.Category != "Miscellaneous / Unaccounted" {
		t.Fatalf("missing misc adjustment: %+v", item.SuggestedAdjustment)
	}
}

func TestAffordabilityVerdicts(t *testing.T) {
	svc, st := testService(t)
	ctx := context.Background()
	if _, err := st.CreateAccount(ctx, models.Account{Name: "SBI", Type: models.AccountBank, Currency: "INR", BalanceMinor: 20_000_00, IncludeInSafeToSpend: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RecordFloorChange(ctx, models.FloorChangeInput{NewAmountMinor: 5_000_00, Reason: "floor"}); err != nil {
		t.Fatal(err)
	}
	safe, err := svc.Affordability(ctx, 1_000_00)
	if err != nil {
		t.Fatal(err)
	}
	if safe.Verdict != "safe" {
		t.Fatalf("verdict = %s", safe.Verdict)
	}
	tight, err := svc.Affordability(ctx, 10_000_00)
	if err != nil {
		t.Fatal(err)
	}
	if tight.Verdict != "tight" {
		t.Fatalf("tight verdict = %s post=%d sts=%d", tight.Verdict, tight.PostPurchaseSafeToSpendMinor, tight.SafeToSpendMinor)
	}
	broke, err := svc.Affordability(ctx, 20_000_00)
	if err != nil {
		t.Fatal(err)
	}
	if broke.Verdict != "breaks_floor" || !broke.BreaksFloor {
		t.Fatalf("breaks = %+v", broke)
	}
}

func TestPaydayRunway(t *testing.T) {
	today := clock.Date(2026, time.December, 22)
	r := PaydayRunway(today, 30, 8_000_00)
	if r.DaysRemaining != 8 {
		t.Fatalf("days = %d", r.DaysRemaining)
	}
	if r.PerDayMinor != 1_000_00 {
		t.Fatalf("per day = %d", r.PerDayMinor)
	}
	if r.NextPayday != "2026-12-30" {
		t.Fatalf("next = %s", r.NextPayday)
	}
	afternoon := clock.Date(2026, time.December, 29).Add(15 * time.Hour)
	later := PaydayRunway(afternoon, 1, 1_70_101_00)
	if later.DaysRemaining != 3 {
		t.Fatalf("calendar days = %d", later.DaysRemaining)
	}
	if later.NextPayday != "2027-01-01" {
		t.Fatalf("next payday = %s", later.NextPayday)
	}
}

func TestFDAndRDValues(t *testing.T) {
	fd := EnrichDeposit(models.Deposit{
		Type: models.DepositFD, PrincipalMinor: 100_000_00, AnnualRateBps: 700, CompoundingPerYear: 4,
		StartDate: "2025-01-01", MaturityDate: "2026-01-01",
	}, clock.Date(2026, time.January, 1))
	if fd.MaturityValueMinor <= fd.PrincipalMinor {
		t.Fatalf("fd maturity %d", fd.MaturityValueMinor)
	}
	rd := EnrichDeposit(models.Deposit{
		Type: models.DepositRD, MonthlyInstallmentMinor: 10_000_00, AnnualRateBps: 680, CompoundingPerYear: 4,
		StartDate: "2025-01-01", MaturityDate: "2026-01-01",
	}, clock.Date(2025, time.July, 1))
	if rd.AccruedValueMinor <= 0 || rd.MaturityValueMinor <= rd.AccruedValueMinor {
		t.Fatalf("rd accrued=%d maturity=%d", rd.AccruedValueMinor, rd.MaturityValueMinor)
	}
}

func TestNetWorthConvertsUSD(t *testing.T) {
	svc, st := testService(t)
	ctx := context.Background()
	if _, err := st.CreateAccount(ctx, models.Account{Name: "SBI", Type: models.AccountBank, Currency: "INR", BalanceMinor: 10_000_00, IncludeInSafeToSpend: true}); err != nil {
		t.Fatal(err)
	}
	price := int64(100_00)
	if _, err := st.CreateHolding(ctx, models.Holding{Broker: "vested", Symbol: "AAPL", Market: "US", Quantity: 2, AvgBuyPriceMinor: 90_00, Currency: "USD", LatestPriceMinor: &price}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.PutFXRate(ctx, models.FXRate{Pair: "USDINR", RateMicros: 80_000_000, AsOf: "2026-12-22"}); err != nil {
		t.Fatal(err)
	}
	nw, err := svc.NetWorth(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// 2 * $100.00 = $200.00 = 20000 cents * 80 = 1_600_000 paise = ₹16,000
	if nw.USStocksINRMinor != 1_600_000 {
		t.Fatalf("us stocks inr = %d", nw.USStocksINRMinor)
	}
	if nw.BanksMinor != 10_000_00 {
		t.Fatalf("banks = %d", nw.BanksMinor)
	}
}
