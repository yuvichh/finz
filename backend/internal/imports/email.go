package imports

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"finz/internal/clock"
	"finz/internal/domain"
	"finz/internal/models"
	"finz/internal/store"
)

type AlertParse struct {
	AmountMinor int64          `json:"amount_minor"`
	Direction   string         `json:"direction"`
	Type        models.TxnType `json:"type"`
	Merchant    string         `json:"merchant,omitempty"`
	UPIVPA      string         `json:"upi_vpa,omitempty"`
	OccurredOn  string         `json:"occurred_on"`
	AccountHint string         `json:"account_hint,omitempty"`
	Category    string         `json:"category"`
	Note        string         `json:"note"`
	Bank        string         `json:"bank,omitempty"`
	Fingerprint string         `json:"fingerprint,omitempty"`
	Duplicate   bool           `json:"duplicate"`
}

type AlertResult struct {
	Parsed      AlertParse           `json:"parsed"`
	Committed   bool                 `json:"committed"`
	Transaction *models.Transaction  `json:"transaction,omitempty"`
}

var (
	amountRe = regexp.MustCompile(`(?i)(?:INR|Rs\.?|₹)\s*([0-9][0-9,]*(?:\.[0-9]{1,2})?)|([0-9][0-9,]*(?:\.[0-9]{1,2})?)\s*(?:INR|Rs\.?)`)
	debitRe  = regexp.MustCompile(`(?i)\b(debited|debit|spent|paid|withdrawn|purchase|sent)\b`)
	creditRe = regexp.MustCompile(`(?i)\b(credited|credit|received|deposited|refund)\b`)
	vpaRe    = regexp.MustCompile(`(?i)\b([a-z0-9.\-_]{2,}@[a-z]{2,})\b`)
	acctRe   = regexp.MustCompile(`(?i)(?:a/?c(?:ount)?(?:\s*no\.?)?|card(?:\s*ending)?|ending)\s*[xX*]*([0-9]{3,6})`)
	dateRes  = []*regexp.Regexp{
		regexp.MustCompile(`\b(\d{2}[-/]\d{2}[-/]\d{2,4})\b`),
		regexp.MustCompile(`\b(\d{2}[A-Za-z]{3}\d{2,4})\b`),
		regexp.MustCompile(`\b(\d{1,2}[- ][A-Za-z]{3}[- ]\d{2,4})\b`),
		regexp.MustCompile(`\b(\d{4}-\d{2}-\d{2})\b`),
	}
	upiMerchantRe = regexp.MustCompile(`(?i)UPI/(?:P2[A-Z]/)?(?:[0-9]+/)?([A-Za-z][A-Za-z0-9 .&'\-]{1,40})`)
	merchantRes  = []*regexp.Regexp{
		upiMerchantRe,
		regexp.MustCompile(`(?i)(?:at|to|towards)\s+([A-Za-z0-9 .&'\-]{3,40})`),
		regexp.MustCompile(`(?i)VPA\s+([^\s]+)`),
	}
)

func ParseAlert(text string) (AlertParse, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return AlertParse{}, fmt.Errorf("empty alert text")
	}
	amt, ok := extractAmount(text)
	if !ok {
		return AlertParse{}, fmt.Errorf("could not find an amount in the alert")
	}
	dir := "debit"
	typ := models.TxnExpense
	signed := -amt
	if creditRe.MatchString(text) && !debitRe.MatchString(text) {
		dir = "credit"
		typ = models.TxnIncome
		signed = amt
	} else if debitRe.MatchString(text) {
		dir = "debit"
	} else if creditRe.MatchString(text) {
		dir = "credit"
		typ = models.TxnIncome
		signed = amt
	}
	vpa := ""
	if m := vpaRe.FindStringSubmatch(text); len(m) > 1 {
		vpa = m[1]
	}
	merchant := extractMerchant(text, vpa)
	date := extractDate(text)
	hint := ""
	if m := acctRe.FindStringSubmatch(text); len(m) > 1 {
		hint = m[1]
	}
	bank := detectBank(text)
	note := merchant
	if note == "" {
		note = firstLine(text)
	}
	if vpa != "" && !strings.Contains(strings.ToLower(note), strings.ToLower(vpa)) {
		note = strings.TrimSpace(note + " " + vpa)
	}
	return AlertParse{
		AmountMinor: signed,
		Direction:   dir,
		Type:        typ,
		Merchant:    merchant,
		UPIVPA:      vpa,
		OccurredOn:  date,
		AccountHint: hint,
		Category:    guessCategory(merchant + " " + text),
		Note:        note,
		Bank:        bank,
	}, nil
}

func HandleAlert(ctx context.Context, st store.Store, svc *domain.Service, text, accountID string, commit bool) (AlertResult, error) {
	parsed, err := ParseAlert(text)
	if err != nil {
		return AlertResult{}, err
	}
	if accountID == "" {
		accountID = matchAccount(ctx, st, parsed)
	}
	if accountID == "" {
		accountID, _ = defaultSpendAccount(ctx, st)
	}
	parsed.Fingerprint = Fingerprint(accountID, parsed.OccurredOn, parsed.AmountMinor, parsed.Note)
	if accountID != "" {
		dup, _ := st.HasImportFingerprint(ctx, parsed.Fingerprint)
		parsed.Duplicate = dup
	}
	out := AlertResult{Parsed: parsed}
	if !commit {
		return out, nil
	}
	if accountID == "" {
		return out, fmt.Errorf("no account available to commit alert")
	}
	if parsed.Duplicate {
		out.Committed = false
		return out, nil
	}
	created, err := svc.ApplyTransaction(ctx, models.Transaction{
		AccountID: accountID, AmountMinor: parsed.AmountMinor, Type: parsed.Type,
		Category: parsed.Category, Note: parsed.Note, OccurredOn: parsed.OccurredOn,
	}, true, nil)
	if err != nil {
		return out, err
	}
	_ = st.PutImportFingerprint(ctx, parsed.Fingerprint, created.ID)
	out.Committed = true
	out.Transaction = &created
	return out, nil
}

func extractAmount(text string) (int64, bool) {
	m := amountRe.FindStringSubmatch(text)
	if m == nil {
		return 0, false
	}
	raw := m[1]
	if raw == "" {
		raw = m[2]
	}
	v, ok := parseAmount(raw)
	if !ok {
		return 0, false
	}
	if v < 0 {
		v = -v
	}
	return v, true
}

func extractMerchant(text, vpa string) string {
	for _, re := range merchantRes {
		if m := re.FindStringSubmatch(text); len(m) > 1 {
			s := strings.TrimSpace(m[1])
			s = strings.Trim(s, ".- ")
			if s != "" && !strings.EqualFold(s, "upi") {
				return trimMerchant(s)
			}
		}
	}
	if vpa != "" {
		return vpa
	}
	return ""
}

func trimMerchant(s string) string {
	lower := strings.ToLower(s)
	for _, sep := range []string{" on ", " dated ", " avl ", " available "} {
		if i := strings.Index(lower, sep); i > 0 {
			s = strings.TrimSpace(s[:i])
			lower = strings.ToLower(s)
		}
	}
	return strings.Trim(s, ".- ")
}

func extractDate(text string) string {
	for _, re := range dateRes {
		if m := re.FindStringSubmatch(text); len(m) > 1 {
			if d := parseDate(m[1]); d != "" {
				return d
			}
			if d := parseDate(normalizeCompactDate(m[1])); d != "" {
				return d
			}
		}
	}
	return clock.FormatDate(clock.Today())
}

func normalizeCompactDate(s string) string {
	// 23Dec26 -> 23-Dec-26
	re := regexp.MustCompile(`(?i)^(\d{2})([A-Za-z]{3})(\d{2,4})$`)
	if m := re.FindStringSubmatch(s); len(m) == 4 {
		return m[1] + "-" + m[2] + "-" + m[3]
	}
	return s
}

func detectBank(text string) string {
	n := strings.ToLower(text)
	switch {
	case strings.Contains(n, "sbi card") || strings.Contains(n, "sbi credit"):
		return "SBI Card"
	case strings.Contains(n, "sbi"):
		return "SBI"
	case strings.Contains(n, "axis"):
		return "Axis"
	case strings.Contains(n, "flex"):
		return "Flex"
	default:
		return ""
	}
}

func matchAccount(ctx context.Context, st store.Store, p AlertParse) string {
	accounts, err := st.ListAccounts(ctx)
	if err != nil {
		return ""
	}
	hint := strings.ToLower(p.AccountHint)
	bank := strings.ToLower(p.Bank)
	for _, a := range accounts {
		blob := strings.ToLower(a.Name + " " + a.Institution + " " + a.Notes)
		if hint != "" && strings.Contains(blob, hint) {
			return a.ID
		}
		if bank != "" && strings.Contains(blob, strings.ToLower(strings.Fields(bank)[0])) {
			if p.Bank == "SBI Card" && a.Type == models.AccountCreditCard {
				return a.ID
			}
			if p.Bank != "SBI Card" && a.Type == models.AccountBank {
				return a.ID
			}
		}
	}
	return ""
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 80 {
		s = s[:80]
	}
	return s
}

var _ = time.RFC3339
