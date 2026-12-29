package domain

import (
	"context"
	"testing"

	"finz/internal/clock"
	"finz/internal/models"
)

func TestMonthSpendIgnoresTransfersAndAdjustments(t *testing.T) {
	svc, st := testService(t)
	ctx := context.Background()
	acct, err := st.CreateAccount(ctx, models.Account{Name: "Sample Bank", Type: models.AccountBank, Currency: "INR", BalanceMinor: 200_000_00, IncludeInSafeToSpend: true})
	if err != nil {
		t.Fatal(err)
	}
	today := clock.FormatDate(clock.Today())
	rows := []models.Transaction{
		{AccountID: acct.ID, AmountMinor: 145_000_00, Type: models.TxnIncome, Category: "Salary", OccurredOn: today},
		{AccountID: acct.ID, AmountMinor: 1_240_00, Type: models.TxnExpense, Category: "Food", OccurredOn: today},
		{AccountID: acct.ID, AmountMinor: 100_00, Type: models.TxnAdjustment, Category: "Miscellaneous / Unaccounted", Note: "Bank check-in miscellaneous / unaccounted", OccurredOn: today},
		{AccountID: acct.ID, AmountMinor: 50_000_00, Type: models.TxnTransfer, Category: "Deposit principal", OccurredOn: today},
		{AccountID: acct.ID, AmountMinor: -10_000_00, Type: models.TxnTransfer, Category: "Goal transfer", OccurredOn: today},
	}
	for _, row := range rows {
		if _, err := svc.ApplyTransaction(ctx, row, true, nil); err != nil {
			t.Fatal(err)
		}
	}
	dash, err := svc.Dashboard(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if dash.MonthSpend.IncomeMinor != 145_000_00 {
		t.Fatalf("income = %d, want salary only", dash.MonthSpend.IncomeMinor)
	}
	if dash.MonthSpend.ExpenseMinor != 1_240_00 {
		t.Fatalf("expense = %d, want food only", dash.MonthSpend.ExpenseMinor)
	}
	got, err := st.GetAccount(ctx, acct.ID)
	if err != nil {
		t.Fatal(err)
	}
	wantBal := int64(200_000_00 + 145_000_00 - 1_240_00 + 100_00 + 50_000_00 - 10_000_00)
	if got.BalanceMinor != wantBal {
		t.Fatalf("balance = %d, want %d", got.BalanceMinor, wantBal)
	}
	if dash.SafeToSpendMinor != got.BalanceMinor-dash.CurrentFloorMinor {
		t.Fatalf("safe to spend = %d", dash.SafeToSpendMinor)
	}
}

func TestDepositCloseCreditsPrincipalAsTransferAndInterestAsIncome(t *testing.T) {
	svc, st := testService(t)
	ctx := context.Background()
	acct, err := st.CreateAccount(ctx, models.Account{Name: "Sample Bank", Type: models.AccountBank, Currency: "INR", BalanceMinor: 10_000_00, IncludeInSafeToSpend: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ApplyTransaction(ctx, models.Transaction{
		AccountID: acct.ID, AmountMinor: 145_000_00, Type: models.TxnIncome, Category: "Salary", OccurredOn: clock.FormatDate(clock.Today()),
	}, true, nil); err != nil {
		t.Fatal(err)
	}
	dep, err := st.CreateDeposit(ctx, models.Deposit{
		Institution: "Sample Credit Union", Type: models.DepositFD, PrincipalMinor: 100_000_00, AnnualRateBps: 700,
		CompoundingPerYear: 4, StartDate: "2025-01-01", MaturityDate: "2026-01-01", Currency: "INR",
	})
	if err != nil {
		t.Fatal(err)
	}
	closedValue := int64(100_270_00)
	closed, err := svc.CloseDeposit(ctx, dep.ID, clock.FormatDate(clock.Today()), &closedValue, acct.ID)
	if err != nil {
		t.Fatal(err)
	}
	if closed.Status != "closed" {
		t.Fatalf("status = %s", closed.Status)
	}
	txns, err := st.ListTransactions(ctx, models.TransactionFilter{})
	if err != nil {
		t.Fatal(err)
	}
	var principal, interest int64
	for _, txn := range txns {
		switch txn.Category {
		case "Deposit principal":
			if txn.Type != models.TxnTransfer {
				t.Fatalf("principal type = %s", txn.Type)
			}
			principal += txn.AmountMinor
		case "Deposit interest":
			if txn.Type != models.TxnIncome {
				t.Fatalf("interest type = %s", txn.Type)
			}
			interest += txn.AmountMinor
		case "Deposit close":
			t.Fatalf("legacy close row still present: %+v", txn)
		}
	}
	if principal != 100_000_00 {
		t.Fatalf("principal = %d", principal)
	}
	if interest != 270_00 {
		t.Fatalf("interest = %d", interest)
	}
	dash, err := svc.Dashboard(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if dash.MonthSpend.IncomeMinor != 145_270_00 {
		t.Fatalf("income = %d, want salary plus interest", dash.MonthSpend.IncomeMinor)
	}
	got, err := st.GetAccount(ctx, acct.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.BalanceMinor != 10_000_00+145_000_00+100_270_00 {
		t.Fatalf("balance = %d", got.BalanceMinor)
	}
}

func TestCheckinAdjustmentIsNotIncomeOrSpend(t *testing.T) {
	svc, st := testService(t)
	ctx := context.Background()
	acct, err := st.CreateAccount(ctx, models.Account{Name: "Sample Bank", Type: models.AccountBank, Currency: "INR", BalanceMinor: 10_000_00, IncludeInSafeToSpend: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CommitCheckin(ctx, []CheckinBalanceInput{{AccountID: acct.ID, ReportedBalanceMinor: 10_000_00}}, nil, "baseline"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CommitCheckin(ctx, []CheckinBalanceInput{{AccountID: acct.ID, ReportedBalanceMinor: 10_100_00}}, nil, "found cash"); err != nil {
		t.Fatal(err)
	}
	dash, err := svc.Dashboard(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if dash.MonthSpend.IncomeMinor != 0 || dash.MonthSpend.ExpenseMinor != 0 {
		t.Fatalf("check-in counted as cash flow: %+v", dash.MonthSpend)
	}
	got, err := st.GetAccount(ctx, acct.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.BalanceMinor != 10_100_00 {
		t.Fatalf("balance = %d", got.BalanceMinor)
	}
}
