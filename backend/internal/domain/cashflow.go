package domain

import (
	"finz/internal/clock"
	"finz/internal/models"
)

// CountsAsEarnedIncome reports whether a transaction belongs in monthly income.
// Transfers, adjustments, deposit principal, and check-in corrections do not.
func CountsAsEarnedIncome(t models.Transaction) bool {
	return t.Type == models.TxnIncome && t.AmountMinor > 0
}

// CountsAsSpend reports whether a transaction belongs in monthly spending.
func CountsAsSpend(t models.Transaction) bool {
	return t.Type == models.TxnExpense && t.AmountMinor < 0
}

func depositPrincipalMinor(d models.Deposit) int64 {
	if d.Type == models.DepositRD {
		if d.PrincipalMinor > 0 {
			return d.PrincipalMinor
		}
		start, err1 := clock.ParseDate(d.StartDate)
		maturity, err2 := clock.ParseDate(d.MaturityDate)
		if err1 != nil || err2 != nil {
			return 0
		}
		return d.MonthlyInstallmentMinor * int64(monthsBetween(start, maturity))
	}
	return d.PrincipalMinor
}
