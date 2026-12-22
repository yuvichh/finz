package seed

import (
	"context"
	"fmt"

	"finz/internal/clock"
	"finz/internal/domain"
	"finz/internal/models"
	"finz/internal/store"
)

func Apply(ctx context.Context, st store.Store, svc *domain.Service) error {
	if err := st.Reset(ctx); err != nil {
		return err
	}
	today := clock.Today()
	monthStart := clock.MonthStart(today)

	// Opening balances are chosen so that after the seeded transactions below,
	// current balances land on round demo figures.
	sbi, err := st.CreateAccount(ctx, models.Account{Name: "SBI Savings", Type: models.AccountBank, Institution: "SBI", Currency: "INR", BalanceMinor: 68_649_00, IncludeInSafeToSpend: true})
	if err != nil {
		return err
	}
	axis, err := st.CreateAccount(ctx, models.Account{Name: "Axis Savings", Type: models.AccountBank, Institution: "Axis", Currency: "INR", BalanceMinor: 63_640_00, IncludeInSafeToSpend: true})
	if err != nil {
		return err
	}
	cash, err := st.CreateAccount(ctx, models.Account{Name: "Cash Wallet", Type: models.AccountCash, Institution: "Cash", Currency: "INR", BalanceMinor: 3_430_00, IncludeInSafeToSpend: true})
	if err != nil {
		return err
	}
	stmt, due := 18, 8
	if _, err := st.CreateAccount(ctx, models.Account{Name: "HDFC Millennia", Type: models.AccountCreditCard, Institution: "HDFC", Currency: "INR", BalanceMinor: 12_480_00, IncludeInSafeToSpend: false, StatementDay: &stmt, DueDay: &due}); err != nil {
		return err
	}
	if _, err := st.CreateAccount(ctx, models.Account{Name: "Zerodha", Type: models.AccountBrokerage, Institution: "Zerodha", Currency: "INR", BalanceMinor: 0, IncludeInSafeToSpend: false}); err != nil {
		return err
	}

	floor := int64(50_000_00)
	if _, err := svc.RecordFloorChange(ctx, models.FloorChangeInput{NewAmountMinor: floor, Reason: "Emergency buffer", Date: clock.FormatDate(monthStart)}); err != nil {
		return err
	}

	txns := []models.Transaction{
		{AccountID: sbi.ID, AmountMinor: 145_000_00, Type: models.TxnIncome, Category: "Salary", Note: "December salary", OccurredOn: clock.FormatDate(monthStart)},
		{AccountID: sbi.ID, AmountMinor: 28_000_00, Type: models.TxnExpense, Category: "Rent", Note: "December rent", OccurredOn: clock.FormatDate(monthStart.AddDate(0, 0, 1))},
		{AccountID: axis.ID, AmountMinor: 1_240_00, Type: models.TxnExpense, Category: "Food", Note: "Groceries", OccurredOn: clock.FormatDate(today.AddDate(0, 0, -2))},
		{AccountID: cash.ID, AmountMinor: 180_00, Type: models.TxnExpense, Category: "Transport", Note: "Auto", OccurredOn: clock.FormatDate(today.AddDate(0, 0, -1))},
		{AccountID: sbi.ID, AmountMinor: 649_00, Type: models.TxnExpense, Category: "Subscriptions", Note: "Streaming", OccurredOn: clock.FormatDate(today.AddDate(0, 0, -3))},
	}
	for _, t := range txns {
		if _, err := svc.ApplyTransaction(ctx, t, true, nil); err != nil {
			return fmt.Errorf("seed txn: %w", err)
		}
	}

	rentDay, emiDay := 1, 5
	_ = rentDay
	if _, err := st.CreateCommitment(ctx, models.Commitment{Name: "Rent", Kind: models.CommitmentBill, AmountMinor: 28_000_00, DueDay: 1, AccountID: sbi.ID, Category: "Rent", Active: true}); err != nil {
		return err
	}
	rem := 14
	if _, err := st.CreateCommitment(ctx, models.Commitment{Name: "Phone EMI", Kind: models.CommitmentEMI, AmountMinor: 3_499_00, DueDay: emiDay, RemainingInstallments: &rem, AccountID: axis.ID, Category: "EMI", Active: true}); err != nil {
		return err
	}
	if _, err := st.CreateCommitment(ctx, models.Commitment{Name: "Internet", Kind: models.CommitmentBill, AmountMinor: 999_00, DueDay: 12, AccountID: sbi.ID, Category: "Utilities", Active: true}); err != nil {
		return err
	}

	if _, err := st.CreateSavingsGoal(ctx, models.SavingsGoal{Name: "Emergency Fund", TargetAmountMinor: 300_000_00, CurrentSavedMinor: 50_000_00, TargetDate: clock.FormatDate(today.AddDate(1, 0, 0)), MonthlyContributionMinor: 15_000_00}); err != nil {
		return err
	}
	if _, err := st.CreateSavingsGoal(ctx, models.SavingsGoal{Name: "Japan Trip", TargetAmountMinor: 180_000_00, CurrentSavedMinor: 42_000_00, TargetDate: clock.FormatDate(today.AddDate(0, 8, 0)), MonthlyContributionMinor: 12_000_00}); err != nil {
		return err
	}

	if _, err := st.CreateDeposit(ctx, models.Deposit{Institution: "SBI", Type: models.DepositFD, PrincipalMinor: 200_000_00, AnnualRateBps: 710, CompoundingPerYear: 4, StartDate: clock.FormatDate(today.AddDate(-1, 0, 0)), MaturityDate: clock.FormatDate(today.AddDate(1, 0, 0)), Currency: "INR"}); err != nil {
		return err
	}
	if _, err := st.CreateDeposit(ctx, models.Deposit{Institution: "Axis", Type: models.DepositRD, MonthlyInstallmentMinor: 10_000_00, AnnualRateBps: 680, CompoundingPerYear: 4, StartDate: clock.FormatDate(today.AddDate(0, -6, 0)), MaturityDate: clock.FormatDate(today.AddDate(0, 6, 0)), Currency: "INR"}); err != nil {
		return err
	}

	rel := int64(1_420_00)
	aapl := int64(198_50)
	if _, err := st.CreateHolding(ctx, models.Holding{Broker: "zerodha", Symbol: "RELIANCE", Market: "IN", Quantity: 12, AvgBuyPriceMinor: 1_280_00, Currency: "INR", LatestPriceMinor: &rel}); err != nil {
		return err
	}
	if _, err := st.CreateHolding(ctx, models.Holding{Broker: "vested", Symbol: "AAPL", Market: "US", Quantity: 4.5, AvgBuyPriceMinor: 172_00, Currency: "USD", LatestPriceMinor: &aapl}); err != nil {
		return err
	}
	if _, err := st.CreateHolding(ctx, models.Holding{Broker: "indmoney", Symbol: "NIFTYBEES", Market: "IN", Quantity: 40, AvgBuyPriceMinor: 245_00, Currency: "INR"}); err != nil {
		return err
	}
	_, err = st.PutFXRate(ctx, models.FXRate{Pair: "USDINR", RateMicros: 83_500_000, AsOf: clock.FormatDate(today)})
	return err
}
