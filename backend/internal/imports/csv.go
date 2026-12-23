package imports

import (
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"finz/internal/clock"
	"finz/internal/domain"
	"finz/internal/models"
	"finz/internal/money"
	"finz/internal/store"
)

type CSVRow struct {
	OccurredOn  string         `json:"occurred_on"`
	AmountMinor int64          `json:"amount_minor"`
	Type        models.TxnType `json:"type"`
	Category    string         `json:"category"`
	Note        string         `json:"note"`
	AccountHint string         `json:"account_hint,omitempty"`
	Fingerprint string         `json:"fingerprint"`
	Duplicate   bool           `json:"duplicate"`
	Matched     bool           `json:"matched"`
}

type CSVPreview struct {
	Format         string   `json:"format"`
	Rows           []CSVRow `json:"rows"`
	NewCount       int      `json:"new_count"`
	DuplicateCount int      `json:"duplicate_count"`
	Skipped        int      `json:"skipped"`
}

type CSVCommitResult struct {
	Preview      CSVPreview            `json:"preview"`
	Imported     []models.Transaction  `json:"imported"`
	SkippedDupes int                   `json:"skipped_dupes"`
}

func PreviewCSV(ctx context.Context, st store.Store, csvText, accountID string) (CSVPreview, error) {
	rows, format, skipped, err := parseCSV(csvText)
	if err != nil {
		return CSVPreview{}, err
	}
	out := CSVPreview{Format: format, Rows: []CSVRow{}, Skipped: skipped}
	for i := range rows {
		fp := Fingerprint(accountID, rows[i].OccurredOn, rows[i].AmountMinor, rows[i].Note)
		rows[i].Fingerprint = fp
		dup, err := st.HasImportFingerprint(ctx, fp)
		if err != nil {
			return out, err
		}
		rows[i].Duplicate = dup
		rows[i].Matched = true
		if dup {
			out.DuplicateCount++
		} else {
			out.NewCount++
		}
		out.Rows = append(out.Rows, rows[i])
	}
	return out, nil
}

func CommitCSV(ctx context.Context, st store.Store, svc *domain.Service, csvText, accountID string) (CSVCommitResult, error) {
	preview, err := PreviewCSV(ctx, st, csvText, accountID)
	if err != nil {
		return CSVCommitResult{}, err
	}
	if accountID == "" {
		accountID, err = defaultSpendAccount(ctx, st)
		if err != nil {
			return CSVCommitResult{}, err
		}
		preview, err = PreviewCSV(ctx, st, csvText, accountID)
		if err != nil {
			return CSVCommitResult{}, err
		}
	}
	result := CSVCommitResult{Preview: preview, Imported: []models.Transaction{}}
	for _, row := range preview.Rows {
		if row.Duplicate {
			result.SkippedDupes++
			continue
		}
		created, err := svc.ApplyTransaction(ctx, models.Transaction{
			AccountID: accountID, AmountMinor: row.AmountMinor, Type: row.Type,
			Category: row.Category, Note: row.Note, OccurredOn: row.OccurredOn,
		}, true, nil)
		if err != nil {
			return result, err
		}
		if err := st.PutImportFingerprint(ctx, row.Fingerprint, created.ID); err != nil {
			return result, err
		}
		result.Imported = append(result.Imported, created)
	}
	return result, nil
}

func Fingerprint(accountID, date string, amount int64, note string) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{accountID, date, fmt.Sprintf("%d", amount), strings.TrimSpace(strings.ToLower(note))}, "|")))
	return hex.EncodeToString(sum[:])
}

func parseCSV(text string) ([]CSVRow, string, int, error) {
	r := csv.NewReader(strings.NewReader(text))
	r.TrimLeadingSpace = true
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	records, err := r.ReadAll()
	if err != nil {
		return nil, "", 0, err
	}
	if len(records) == 0 {
		return nil, "", 0, fmt.Errorf("empty csv")
	}
	headerIdx := 0
	for i, rec := range records {
		if looksLikeHeader(rec) {
			headerIdx = i
			break
		}
	}
	header := normalize(records[headerIdx])
	format := detectFormat(header)
	var rows []CSVRow
	skipped := 0
	for _, rec := range records[headerIdx+1:] {
		if emptyRecord(rec) {
			continue
		}
		row, ok := parseRecord(format, header, rec)
		if !ok {
			skipped++
			continue
		}
		rows = append(rows, row)
	}
	return rows, format, skipped, nil
}

func detectFormat(header []string) string {
	joined := strings.Join(header, "|")
	switch {
	case strings.Contains(joined, "wallet") && (strings.Contains(joined, "category") || strings.Contains(joined, "amount")):
		return "spendee"
	case strings.Contains(joined, "account") && strings.Contains(joined, "payee"):
		return "flow"
	case strings.Contains(joined, "txn date") || strings.Contains(joined, "value date") || (strings.Contains(joined, "debit") && strings.Contains(joined, "credit") && strings.Contains(joined, "description")):
		return "sbi"
	case strings.Contains(joined, "tran date") || strings.Contains(joined, "particulars") || (strings.Contains(joined, "dr") && strings.Contains(joined, "cr")):
		return "axis"
	default:
		return "generic"
	}
}

func parseRecord(format string, header, rec []string) (CSVRow, bool) {
	get := func(names ...string) string {
		for i, h := range header {
			for _, n := range names {
				if h == n && i < len(rec) {
					return strings.TrimSpace(rec[i])
				}
			}
		}
		return ""
	}
	switch format {
	case "spendee", "flow":
		date := parseDate(get("date", "made on", "datetime"))
		amt, ok := parseAmount(get("amount", "value"))
		if date == "" || !ok {
			return CSVRow{}, false
		}
		typ := models.TxnExpense
		if amt > 0 && strings.Contains(strings.ToLower(get("type")), "income") {
			typ = models.TxnIncome
		} else if amt > 0 && !strings.EqualFold(get("type"), "expense") && get("type") != "" && !strings.Contains(strings.ToLower(get("type")), "exp") {
			if strings.Contains(strings.ToLower(get("type")), "inc") {
				typ = models.TxnIncome
			}
		}
		if amt > 0 && typ == models.TxnExpense {
			amt = -amt
		}
		if amt < 0 && typ == models.TxnIncome {
			amt = -amt
		}
		note := firstNonEmpty(get("note", "notes", "payee", "description"), get("category name", "category"))
		cat := firstNonEmpty(get("category name", "category"), guessCategory(note))
		return CSVRow{OccurredOn: date, AmountMinor: amt, Type: typ, Category: cat, Note: note, AccountHint: get("wallet", "account")}, true
	case "sbi", "axis":
		date := parseDate(get("txn date", "tran date", "transaction date", "date", "value date"))
		debit, _ := parseAmount(get("debit", "dr", "withdrawal"))
		credit, _ := parseAmount(get("credit", "cr", "deposit"))
		if date == "" || (debit == 0 && credit == 0) {
			return CSVRow{}, false
		}
		note := firstNonEmpty(get("description", "particulars", "narration", "remarks"), "Bank import")
		if debit < 0 {
			debit = -debit
		}
		if credit < 0 {
			credit = -credit
		}
		if debit > 0 {
			return CSVRow{OccurredOn: date, AmountMinor: -debit, Type: models.TxnExpense, Category: guessCategory(note), Note: note}, true
		}
		return CSVRow{OccurredOn: date, AmountMinor: credit, Type: models.TxnIncome, Category: guessCategory(note), Note: note}, true
	default:
		date := parseDate(get("date", "txn date", "tran date", "occurred_on"))
		amt, ok := parseAmount(get("amount", "amount_minor"))
		if date == "" || !ok {
			return CSVRow{}, false
		}
		typ := models.TxnExpense
		if amt > 0 {
			typ = models.TxnIncome
		}
		note := firstNonEmpty(get("note", "description", "narration"), "CSV import")
		return CSVRow{OccurredOn: date, AmountMinor: amt, Type: typ, Category: guessCategory(note), Note: note}, true
	}
}

func looksLikeHeader(rec []string) bool {
	joined := strings.ToLower(strings.Join(rec, " "))
	keys := []string{"date", "amount", "debit", "credit", "wallet", "particulars", "description", "symbol"}
	hits := 0
	for _, k := range keys {
		if strings.Contains(joined, k) {
			hits++
		}
	}
	return hits >= 2
}

func normalize(cols []string) []string {
	out := make([]string, len(cols))
	for i, c := range cols {
		s := strings.ToLower(strings.TrimSpace(c))
		s = strings.ReplaceAll(s, "_", " ")
		s = strings.Trim(s, " .")
		out[i] = s
	}
	return out
}

func emptyRecord(rec []string) bool {
	for _, c := range rec {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

func parseAmount(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	if s == "" || s == "-" {
		return 0, false
	}
	neg := false
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		neg = true
		s = strings.TrimSuffix(strings.TrimPrefix(s, "("), ")")
	}
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, "₹", "")
	s = strings.ReplaceAll(s, "INR", "")
	s = strings.ReplaceAll(s, "Rs.", "")
	s = strings.ReplaceAll(s, "Rs", "")
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "-") {
		neg = true
		s = strings.TrimPrefix(s, "-")
	}
	if strings.HasPrefix(s, "+") {
		s = strings.TrimPrefix(s, "+")
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	v := money.RoundINR(f)
	if neg {
		v = -v
	}
	return v, true
}

func parseDate(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	layouts := []string{
		"2006-01-02", "02-01-2006", "02/01/2006", "01/02/2006", "02-01-06", "02/01/06",
		"02 Jan 2006", "2 Jan 2006", "02-Jan-2006", "02-Jan-06", "2-Jan-06",
		time.RFC3339, "2006-01-02 15:04:05", "02/01/2006 15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, s, clock.Location()); err == nil {
			return clock.FormatDate(t)
		}
	}
	if len(s) >= 10 {
		if t, err := clock.ParseDate(s[:10]); err == nil {
			return clock.FormatDate(t)
		}
	}
	return ""
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func defaultSpendAccount(ctx context.Context, st store.Store) (string, error) {
	accounts, err := st.ListAccounts(ctx)
	if err != nil {
		return "", err
	}
	for _, a := range accounts {
		if a.IncludeInSafeToSpend && (a.Type == models.AccountBank || a.Type == models.AccountCash) {
			return a.ID, nil
		}
	}
	if len(accounts) > 0 {
		return accounts[0].ID, nil
	}
	return "", fmt.Errorf("no account available for import")
}

func guessCategory(note string) string {
	n := strings.ToLower(note)
	switch {
	case strings.Contains(n, "swiggy") || strings.Contains(n, "zomato") || strings.Contains(n, "restaurant"):
		return "Food"
	case strings.Contains(n, "uber") || strings.Contains(n, "ola") || strings.Contains(n, "metro") || strings.Contains(n, "irctc"):
		return "Transport"
	case strings.Contains(n, "amazon") || strings.Contains(n, "flipkart") || strings.Contains(n, "myntra"):
		return "Shopping"
	case strings.Contains(n, "salary"):
		return "Salary"
	case strings.Contains(n, "rent"):
		return "Rent"
	case strings.Contains(n, "airtel") || strings.Contains(n, "jio") || strings.Contains(n, "electric"):
		return "Utilities"
	default:
		return "Uncategorized"
	}
}

// silence unused import if io is needed later
var _ = io.EOF
