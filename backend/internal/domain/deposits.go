package domain

import (
	"math"
	"time"

	"finz/internal/clock"
	"finz/internal/models"
)

func yearsBetween(start, end time.Time) float64 {
	if !end.After(start) {
		return 0
	}
	return end.Sub(start).Hours() / (24 * 365.25)
}

func monthsBetween(start, end time.Time) int {
	if !end.After(start) {
		return 0
	}
	y := end.Year() - start.Year()
	m := int(end.Month()) - int(start.Month())
	n := y*12 + m
	if end.Day() < start.Day() {
		n--
	}
	if n < 0 {
		return 0
	}
	return n
}

func compoundValue(principal int64, annualRateBps, compoundingPerYear int, years float64) int64 {
	if principal <= 0 || years <= 0 {
		return principal
	}
	if compoundingPerYear <= 0 {
		compoundingPerYear = 4
	}
	r := float64(annualRateBps) / 10000.0
	n := float64(compoundingPerYear)
	v := float64(principal) * math.Pow(1+r/n, n*years)
	return int64(math.Round(v))
}

func rdValue(installment int64, annualRateBps, compoundingPerYear, months int) int64 {
	if installment <= 0 || months <= 0 {
		return 0
	}
	if compoundingPerYear <= 0 {
		compoundingPerYear = 4
	}
	r := float64(annualRateBps) / 10000.0
	monthlyRate := r / 12.0
	var total float64
	for i := 0; i < months; i++ {
		remainingMonths := months - i
		// Each installment compounds for the months it has been deposited.
		total += float64(installment) * math.Pow(1+monthlyRate, float64(remainingMonths))
	}
	_ = compoundingPerYear
	return int64(math.Round(total))
}

func EnrichDeposit(d models.Deposit, asOf time.Time) models.Deposit {
	start, err1 := clock.ParseDate(d.StartDate)
	maturity, err2 := clock.ParseDate(d.MaturityDate)
	if err1 != nil || err2 != nil {
		return d
	}
	asOf = asOf.In(clock.Location())
	eval := asOf
	if d.Status == "closed" {
		if closed, err := clock.ParseDate(d.ClosedOn); err == nil {
			eval = closed
		}
	}
	if eval.After(maturity) {
		eval = maturity
	}
	switch d.Type {
	case models.DepositRD:
		elapsed := monthsBetween(start, eval)
		total := monthsBetween(start, maturity)
		d.AccruedValueMinor = rdValue(d.MonthlyInstallmentMinor, d.AnnualRateBps, d.CompoundingPerYear, elapsed)
		d.MaturityValueMinor = rdValue(d.MonthlyInstallmentMinor, d.AnnualRateBps, d.CompoundingPerYear, total)
		if d.PrincipalMinor == 0 {
			d.PrincipalMinor = d.MonthlyInstallmentMinor * int64(total)
		}
	default:
		d.AccruedValueMinor = compoundValue(d.PrincipalMinor, d.AnnualRateBps, d.CompoundingPerYear, yearsBetween(start, eval))
		d.MaturityValueMinor = compoundValue(d.PrincipalMinor, d.AnnualRateBps, d.CompoundingPerYear, yearsBetween(start, maturity))
	}
	return d
}
