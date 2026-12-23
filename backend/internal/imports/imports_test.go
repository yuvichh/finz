package imports

import (
	"context"
	"path/filepath"
	"testing"

	"finz/internal/domain"
	"finz/internal/models"
	"finz/internal/store"
)

func TestSpendeeAndSBIDedupe(t *testing.T) {
	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "finz.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	acct, err := st.CreateAccount(ctx, models.Account{Name: "SBI Savings", Type: models.AccountBank, Institution: "SBI", Currency: "INR", BalanceMinor: 10000000, IncludeInSafeToSpend: true})
	if err != nil {
		t.Fatal(err)
	}
	svc := domain.New(st)
	spendee := "Date,Wallet,Type,Category name,Amount,Currency,Note\n2026-12-21,SBI,Expense,Food,-250.00,INR,Lunch\n"
	preview, err := PreviewCSV(ctx, st, spendee, acct.ID)
	if err != nil {
		t.Fatal(err)
	}
	if preview.Format != "spendee" || preview.NewCount != 1 {
		t.Fatalf("%+v", preview)
	}
	commit, err := CommitCSV(ctx, st, svc, spendee, acct.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(commit.Imported) != 1 {
		t.Fatalf("imported %d", len(commit.Imported))
	}
	again, err := CommitCSV(ctx, st, svc, spendee, acct.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.SkippedDupes != 1 || len(again.Imported) != 0 {
		t.Fatalf("dedupe failed %+v", again)
	}

	sbi := "Txn Date,Value Date,Description,Ref No./Cheque No.,Branch Code,Debit,Credit,Balance\n22-12-2026,22-12-2026,UPI/Zomato,123,0001,499.00,,10000.00\n"
	p2, err := PreviewCSV(ctx, st, sbi, acct.ID)
	if err != nil {
		t.Fatal(err)
	}
	if p2.Format != "sbi" || p2.NewCount != 1 || p2.Rows[0].AmountMinor != -49900 {
		t.Fatalf("%+v", p2)
	}
}

func TestAxisCSV(t *testing.T) {
	csv := "Tran Date,CHQNO,PARTICULARS,DR,CR,BAL,SOL\n21-12-2026,,UPI/SWIGGY,320.50,,5000,123\n"
	rows, format, _, err := parseCSV(csv)
	if err != nil {
		t.Fatal(err)
	}
	if format != "axis" || len(rows) != 1 || rows[0].AmountMinor != -32050 {
		t.Fatalf("%s %+v", format, rows)
	}
}

func TestEmailAlerts(t *testing.T) {
	sbi := "Dear Customer, INR 1,250.00 debited from A/c XX4521 on 22-12-26. Info: UPI/123456/Swiggy. Avl Bal INR 45,000.00"
	p, err := ParseAlert(sbi)
	if err != nil {
		t.Fatal(err)
	}
	if p.AmountMinor != -125000 || p.Direction != "debit" || p.AccountHint != "4521" {
		t.Fatalf("%+v", p)
	}
	if p.Category != "Food" {
		t.Fatalf("category %s merchant %s", p.Category, p.Merchant)
	}

	axis := "Axis Bank: INR 899.00 has been debited from A/c no. XX8899 on 21-12-2026 14:22:11 IST. Info- UPI/P2M/123/Zomato."
	p, err = ParseAlert(axis)
	if err != nil {
		t.Fatal(err)
	}
	if p.Bank != "Axis" || p.AmountMinor != -89900 {
		t.Fatalf("%+v", p)
	}

	card := "Rs.2,499.00 spent on your SBI Credit Card ending 1234 at AMAZON on 20-12-26."
	p, err = ParseAlert(card)
	if err != nil {
		t.Fatal(err)
	}
	if p.Bank != "SBI Card" || p.Category != "Shopping" || p.AccountHint != "1234" || p.Merchant != "AMAZON" {
		t.Fatalf("%+v", p)
	}

	flex := "Rs 350.00 spent on Flex card at Uber on 19-12-2026"
	p, err = ParseAlert(flex)
	if err != nil {
		t.Fatal(err)
	}
	if p.Bank != "Flex" || p.Category != "Transport" {
		t.Fatalf("%+v", p)
	}

	credit := "INR 50,000.00 credited to A/c XX4521 on 01-12-26. Info: SALARY"
	p, err = ParseAlert(credit)
	if err != nil {
		t.Fatal(err)
	}
	if p.Direction != "credit" || p.AmountMinor != 5000000 {
		t.Fatalf("%+v", p)
	}
}

func TestEmailCommit(t *testing.T) {
	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "finz.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	if _, err := st.CreateAccount(ctx, models.Account{Name: "SBI Savings", Type: models.AccountBank, Institution: "SBI", Currency: "INR", BalanceMinor: 10000000, IncludeInSafeToSpend: true}); err != nil {
		t.Fatal(err)
	}
	svc := domain.New(st)
	text := "Dear SBI User, INR 500.00 debited from A/c X4521 on 23-12-26 transfer to VPA merchant@upi"
	preview, err := HandleAlert(ctx, st, svc, text, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if preview.Committed {
		t.Fatal("preview committed")
	}
	committed, err := HandleAlert(ctx, st, svc, text, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if !committed.Committed || committed.Transaction == nil {
		t.Fatalf("%+v", committed)
	}
	again, err := HandleAlert(ctx, st, svc, text, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if again.Committed {
		t.Fatal("duplicate alert committed")
	}
}
