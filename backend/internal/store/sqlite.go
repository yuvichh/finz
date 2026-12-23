package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"finz/internal/clock"
	"finz/internal/models"
	"finz/internal/secrets"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

type SQLite struct {
	db  *sql.DB
	box *secrets.Box
}

func OpenSQLite(path string) (*SQLite, error) {
	dsn := path
	if !strings.Contains(dsn, "?") {
		dsn = path + "?_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)&_pragma=journal_mode(WAL)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	keyDir := filepath.Dir(path)
	if path == ":memory:" || strings.Contains(path, "mode=memory") {
		keyDir = ""
	}
	box, err := secrets.LoadOrCreate(keyDir)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	s := &SQLite{db: db, box: box}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *SQLite) Close() error { return s.db.Close() }

func (s *SQLite) migrate() error {
	files := []struct {
		version int
		name    string
	}{
		{1, "migrations/001_init.sql"},
		{2, "migrations/002_phase2.sql"},
	}
	for _, f := range files {
		body, err := migrationFS.ReadFile(f.name)
		if err != nil {
			return err
		}
		if _, err := s.db.Exec(string(body)); err != nil {
			return fmt.Errorf("migrate %s: %w", f.name, err)
		}
		if _, err := s.db.Exec(`INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (?, ?)`, f.version, clock.Now().Format(time.RFC3339)); err != nil {
			return err
		}
	}
	return nil
}

func nowStamp() string { return clock.Now().Format(time.RFC3339Nano) }

func newID() string { return uuid.NewString() }

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func scanAccount(scanner interface{ Scan(dest ...any) error }) (models.Account, error) {
	var a models.Account
	var include int
	var stmt, due sql.NullInt64
	err := scanner.Scan(&a.ID, &a.Name, &a.Type, &a.Institution, &a.Currency, &a.BalanceMinor, &include, &stmt, &due, &a.Notes, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return a, err
	}
	a.IncludeInSafeToSpend = include == 1
	if stmt.Valid {
		v := int(stmt.Int64)
		a.StatementDay = &v
	}
	if due.Valid {
		v := int(due.Int64)
		a.DueDay = &v
	}
	return a, nil
}

const accountCols = `id, name, type, institution, currency, balance_minor, include_in_safe_to_spend, statement_day, due_day, notes, created_at, updated_at`

func (s *SQLite) GetSettings(ctx context.Context) (models.Settings, error) {
	var st models.Settings
	err := s.db.QueryRowContext(ctx, `SELECT payday_day, timezone, current_floor_minor FROM settings WHERE id = 1`).
		Scan(&st.PaydayDay, &st.Timezone, &st.CurrentFloorMinor)
	return st, err
}

func (s *SQLite) UpdateSettings(ctx context.Context, paydayDay *int, floorMinor *int64) (models.Settings, error) {
	cur, err := s.GetSettings(ctx)
	if err != nil {
		return cur, err
	}
	if paydayDay != nil {
		cur.PaydayDay = *paydayDay
	}
	if floorMinor != nil {
		cur.CurrentFloorMinor = *floorMinor
	}
	_, err = s.db.ExecContext(ctx, `UPDATE settings SET payday_day = ?, current_floor_minor = ? WHERE id = 1`, cur.PaydayDay, cur.CurrentFloorMinor)
	return cur, err
}

func (s *SQLite) ListAccounts(ctx context.Context) ([]models.Account, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+accountCols+` FROM accounts ORDER BY type, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Account
	for rows.Next() {
		a, err := scanAccount(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	if out == nil {
		out = []models.Account{}
	}
	return out, rows.Err()
}

func (s *SQLite) GetAccount(ctx context.Context, id string) (models.Account, error) {
	return scanAccount(s.db.QueryRowContext(ctx, `SELECT `+accountCols+` FROM accounts WHERE id = ?`, id))
}

func (s *SQLite) CreateAccount(ctx context.Context, a models.Account) (models.Account, error) {
	if a.ID == "" {
		a.ID = newID()
	}
	if a.Currency == "" {
		a.Currency = "INR"
	}
	ts := nowStamp()
	a.CreatedAt, a.UpdatedAt = ts, ts
	_, err := s.db.ExecContext(ctx, `INSERT INTO accounts (`+accountCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		a.ID, a.Name, a.Type, a.Institution, a.Currency, a.BalanceMinor, boolToInt(a.IncludeInSafeToSpend), a.StatementDay, a.DueDay, a.Notes, a.CreatedAt, a.UpdatedAt)
	return a, err
}

func (s *SQLite) UpdateAccount(ctx context.Context, a models.Account) (models.Account, error) {
	a.UpdatedAt = nowStamp()
	_, err := s.db.ExecContext(ctx, `UPDATE accounts SET name=?, type=?, institution=?, currency=?, balance_minor=?, include_in_safe_to_spend=?, statement_day=?, due_day=?, notes=?, updated_at=? WHERE id=?`,
		a.Name, a.Type, a.Institution, a.Currency, a.BalanceMinor, boolToInt(a.IncludeInSafeToSpend), a.StatementDay, a.DueDay, a.Notes, a.UpdatedAt, a.ID)
	return a, err
}

func (s *SQLite) DeleteAccount(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM accounts WHERE id = ?`, id)
	return err
}

func (s *SQLite) SetAccountBalance(ctx context.Context, id string, balance int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE accounts SET balance_minor = ?, updated_at = ? WHERE id = ?`, balance, nowStamp(), id)
	return err
}

func scanTxn(scanner interface{ Scan(dest ...any) error }) (models.Transaction, error) {
	var t models.Transaction
	err := scanner.Scan(&t.ID, &t.AccountID, &t.AmountMinor, &t.Type, &t.Category, &t.Note, &t.OccurredOn, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

const txnCols = `id, account_id, amount_minor, type, category, note, occurred_on, created_at, updated_at`

func (s *SQLite) ListTransactions(ctx context.Context, f models.TransactionFilter) ([]models.Transaction, error) {
	q := `SELECT ` + txnCols + ` FROM transactions WHERE 1=1`
	args := []any{}
	if f.Month != "" {
		q += ` AND occurred_on LIKE ?`
		args = append(args, f.Month+"%")
	}
	if f.AccountID != "" {
		q += ` AND account_id = ?`
		args = append(args, f.AccountID)
	}
	if f.Category != "" {
		q += ` AND category = ?`
		args = append(args, f.Category)
	}
	if f.Type != "" {
		q += ` AND type = ?`
		args = append(args, f.Type)
	}
	if f.Query != "" {
		q += ` AND (note LIKE ? OR category LIKE ?)`
		like := "%" + f.Query + "%"
		args = append(args, like, like)
	}
	q += ` ORDER BY occurred_on DESC, created_at DESC`
	if f.Limit > 0 {
		q += ` LIMIT ?`
		args = append(args, f.Limit)
	}
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Transaction
	for rows.Next() {
		t, err := scanTxn(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	if out == nil {
		out = []models.Transaction{}
	}
	return out, rows.Err()
}

func (s *SQLite) GetTransaction(ctx context.Context, id string) (models.Transaction, error) {
	return scanTxn(s.db.QueryRowContext(ctx, `SELECT `+txnCols+` FROM transactions WHERE id = ?`, id))
}

func (s *SQLite) CreateTransaction(ctx context.Context, t models.Transaction) (models.Transaction, error) {
	if t.ID == "" {
		t.ID = newID()
	}
	ts := nowStamp()
	t.CreatedAt, t.UpdatedAt = ts, ts
	_, err := s.db.ExecContext(ctx, `INSERT INTO transactions (`+txnCols+`) VALUES (?,?,?,?,?,?,?,?,?)`,
		t.ID, t.AccountID, t.AmountMinor, t.Type, t.Category, t.Note, t.OccurredOn, t.CreatedAt, t.UpdatedAt)
	return t, err
}

func (s *SQLite) UpdateTransaction(ctx context.Context, t models.Transaction) (models.Transaction, error) {
	t.UpdatedAt = nowStamp()
	_, err := s.db.ExecContext(ctx, `UPDATE transactions SET account_id=?, amount_minor=?, type=?, category=?, note=?, occurred_on=?, updated_at=? WHERE id=?`,
		t.AccountID, t.AmountMinor, t.Type, t.Category, t.Note, t.OccurredOn, t.UpdatedAt, t.ID)
	return t, err
}

func (s *SQLite) DeleteTransaction(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM transactions WHERE id = ?`, id)
	return err
}

func (s *SQLite) SumTransactionsSince(ctx context.Context, accountID, sinceDate, sinceTime string) (int64, int64, int64, error) {
	q := `SELECT amount_minor, type FROM transactions WHERE account_id = ? AND (occurred_on > ? OR (occurred_on = ? AND created_at > ?))`
	args := []any{accountID, sinceDate, sinceDate, sinceTime}
	if sinceTime == "" {
		q = `SELECT amount_minor, type FROM transactions WHERE account_id = ? AND occurred_on > ?`
		args = []any{accountID, sinceDate}
	}
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return 0, 0, 0, err
	}
	defer rows.Close()
	var spend, income, net int64
	for rows.Next() {
		var amt int64
		var typ string
		if err := rows.Scan(&amt, &typ); err != nil {
			return 0, 0, 0, err
		}
		net += amt
		if amt < 0 {
			spend += -amt
		} else if amt > 0 {
			income += amt
		}
	}
	return spend, income, net, rows.Err()
}

func (s *SQLite) ListFloorChanges(ctx context.Context) ([]models.FloorChange, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, date, previous_amount_minor, new_amount_minor, reason, created_at FROM floor_changes ORDER BY date DESC, created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.FloorChange
	for rows.Next() {
		var c models.FloorChange
		if err := rows.Scan(&c.ID, &c.Date, &c.PreviousAmountMinor, &c.NewAmountMinor, &c.Reason, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if out == nil {
		out = []models.FloorChange{}
	}
	return out, rows.Err()
}

func (s *SQLite) CreateFloorChange(ctx context.Context, c models.FloorChange) (models.FloorChange, error) {
	if c.ID == "" {
		c.ID = newID()
	}
	c.CreatedAt = nowStamp()
	_, err := s.db.ExecContext(ctx, `INSERT INTO floor_changes (id, date, previous_amount_minor, new_amount_minor, reason, created_at) VALUES (?,?,?,?,?,?)`,
		c.ID, c.Date, c.PreviousAmountMinor, c.NewAmountMinor, c.Reason, c.CreatedAt)
	return c, err
}

func (s *SQLite) LatestCheckin(ctx context.Context) (*models.Checkin, error) {
	var c models.Checkin
	err := s.db.QueryRowContext(ctx, `SELECT id, checked_at, notes FROM checkins ORDER BY checked_at DESC LIMIT 1`).Scan(&c.ID, &c.CheckedAt, &c.Notes)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *SQLite) LatestCheckinForAccount(ctx context.Context, accountID string) (*models.Checkin, *models.CheckinBalance, error) {
	var c models.Checkin
	var b models.CheckinBalance
	err := s.db.QueryRowContext(ctx, `
		SELECT c.id, c.checked_at, c.notes, b.account_id, b.reported_balance_minor
		FROM checkins c
		JOIN checkin_balances b ON b.checkin_id = c.id
		WHERE b.account_id = ?
		ORDER BY c.checked_at DESC LIMIT 1`, accountID).
		Scan(&c.ID, &c.CheckedAt, &c.Notes, &b.AccountID, &b.ReportedBalanceMinor)
	if err == sql.ErrNoRows {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	return &c, &b, nil
}

func (s *SQLite) CreateCheckin(ctx context.Context, c models.Checkin) (models.Checkin, error) {
	if c.ID == "" {
		c.ID = newID()
	}
	if c.CheckedAt == "" {
		c.CheckedAt = nowStamp()
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return c, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `INSERT INTO checkins (id, checked_at, notes) VALUES (?,?,?)`, c.ID, c.CheckedAt, c.Notes); err != nil {
		return c, err
	}
	for _, b := range c.Balances {
		if _, err := tx.ExecContext(ctx, `INSERT INTO checkin_balances (checkin_id, account_id, reported_balance_minor) VALUES (?,?,?)`, c.ID, b.AccountID, b.ReportedBalanceMinor); err != nil {
			return c, err
		}
	}
	return c, tx.Commit()
}

func scanCommitment(scanner interface{ Scan(dest ...any) error }) (models.Commitment, error) {
	var c models.Commitment
	var rem sql.NullInt64
	var acct sql.NullString
	var active int
	err := scanner.Scan(&c.ID, &c.Name, &c.Kind, &c.AmountMinor, &c.DueDay, &rem, &acct, &c.Category, &active, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return c, err
	}
	c.Active = active == 1
	if rem.Valid {
		v := int(rem.Int64)
		c.RemainingInstallments = &v
	}
	if acct.Valid {
		c.AccountID = acct.String
	}
	return c, nil
}

func (s *SQLite) ListCommitments(ctx context.Context, month string) ([]models.Commitment, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT c.id, c.name, c.kind, c.amount_minor, c.due_day, c.remaining_installments, c.account_id, c.category, c.active, c.created_at, c.updated_at,
		       COALESCE(p.paid, 0)
		FROM commitments c
		LEFT JOIN commitment_payments p ON p.commitment_id = c.id AND p.month = ?
		ORDER BY c.due_day, c.name`, month)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Commitment
	for rows.Next() {
		var c models.Commitment
		var rem sql.NullInt64
		var acct sql.NullString
		var active, paid int
		if err := rows.Scan(&c.ID, &c.Name, &c.Kind, &c.AmountMinor, &c.DueDay, &rem, &acct, &c.Category, &active, &c.CreatedAt, &c.UpdatedAt, &paid); err != nil {
			return nil, err
		}
		c.Active = active == 1
		c.PaidThisMonth = paid == 1
		if rem.Valid {
			v := int(rem.Int64)
			c.RemainingInstallments = &v
		}
		if acct.Valid {
			c.AccountID = acct.String
		}
		out = append(out, c)
	}
	if out == nil {
		out = []models.Commitment{}
	}
	return out, rows.Err()
}

func (s *SQLite) GetCommitment(ctx context.Context, id string) (models.Commitment, error) {
	return scanCommitment(s.db.QueryRowContext(ctx, `SELECT id, name, kind, amount_minor, due_day, remaining_installments, account_id, category, active, created_at, updated_at FROM commitments WHERE id = ?`, id))
}

func (s *SQLite) CreateCommitment(ctx context.Context, c models.Commitment) (models.Commitment, error) {
	if c.ID == "" {
		c.ID = newID()
	}
	ts := nowStamp()
	c.CreatedAt, c.UpdatedAt = ts, ts
	if !c.Active {
		c.Active = true
	}
	var acct any
	if c.AccountID != "" {
		acct = c.AccountID
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO commitments (id, name, kind, amount_minor, due_day, remaining_installments, account_id, category, active, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		c.ID, c.Name, c.Kind, c.AmountMinor, c.DueDay, c.RemainingInstallments, acct, c.Category, boolToInt(c.Active), c.CreatedAt, c.UpdatedAt)
	return c, err
}

func (s *SQLite) UpdateCommitment(ctx context.Context, c models.Commitment) (models.Commitment, error) {
	c.UpdatedAt = nowStamp()
	var acct any
	if c.AccountID != "" {
		acct = c.AccountID
	}
	_, err := s.db.ExecContext(ctx, `UPDATE commitments SET name=?, kind=?, amount_minor=?, due_day=?, remaining_installments=?, account_id=?, category=?, active=?, updated_at=? WHERE id=?`,
		c.Name, c.Kind, c.AmountMinor, c.DueDay, c.RemainingInstallments, acct, c.Category, boolToInt(c.Active), c.UpdatedAt, c.ID)
	return c, err
}

func (s *SQLite) DeleteCommitment(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM commitments WHERE id = ?`, id)
	return err
}

func (s *SQLite) SetCommitmentPaid(ctx context.Context, id, month string, paid bool, txnID string) error {
	var paidAt any
	if paid {
		paidAt = nowStamp()
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO commitment_payments (commitment_id, month, paid, paid_at, transaction_id) VALUES (?,?,?,?,?)
		ON CONFLICT(commitment_id, month) DO UPDATE SET paid=excluded.paid, paid_at=excluded.paid_at, transaction_id=excluded.transaction_id`,
		id, month, boolToInt(paid), paidAt, txnID)
	return err
}

func scanGoal(scanner interface{ Scan(dest ...any) error }) (models.SavingsGoal, error) {
	var g models.SavingsGoal
	err := scanner.Scan(&g.ID, &g.Name, &g.TargetAmountMinor, &g.CurrentSavedMinor, &g.TargetDate, &g.MonthlyContributionMinor, &g.CreatedAt, &g.UpdatedAt)
	return g, err
}

func (s *SQLite) ListSavingsGoals(ctx context.Context) ([]models.SavingsGoal, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, target_amount_minor, current_saved_minor, target_date, monthly_contribution_minor, created_at, updated_at FROM savings_goals ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.SavingsGoal
	for rows.Next() {
		g, err := scanGoal(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	if out == nil {
		out = []models.SavingsGoal{}
	}
	return out, rows.Err()
}

func (s *SQLite) GetSavingsGoal(ctx context.Context, id string) (models.SavingsGoal, error) {
	return scanGoal(s.db.QueryRowContext(ctx, `SELECT id, name, target_amount_minor, current_saved_minor, target_date, monthly_contribution_minor, created_at, updated_at FROM savings_goals WHERE id = ?`, id))
}

func (s *SQLite) CreateSavingsGoal(ctx context.Context, g models.SavingsGoal) (models.SavingsGoal, error) {
	if g.ID == "" {
		g.ID = newID()
	}
	ts := nowStamp()
	g.CreatedAt, g.UpdatedAt = ts, ts
	_, err := s.db.ExecContext(ctx, `INSERT INTO savings_goals (id, name, target_amount_minor, current_saved_minor, target_date, monthly_contribution_minor, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?)`,
		g.ID, g.Name, g.TargetAmountMinor, g.CurrentSavedMinor, g.TargetDate, g.MonthlyContributionMinor, g.CreatedAt, g.UpdatedAt)
	return g, err
}

func (s *SQLite) UpdateSavingsGoal(ctx context.Context, g models.SavingsGoal) (models.SavingsGoal, error) {
	g.UpdatedAt = nowStamp()
	_, err := s.db.ExecContext(ctx, `UPDATE savings_goals SET name=?, target_amount_minor=?, current_saved_minor=?, target_date=?, monthly_contribution_minor=?, updated_at=? WHERE id=?`,
		g.Name, g.TargetAmountMinor, g.CurrentSavedMinor, g.TargetDate, g.MonthlyContributionMinor, g.UpdatedAt, g.ID)
	return g, err
}

func (s *SQLite) DeleteSavingsGoal(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM savings_goals WHERE id = ?`, id)
	return err
}

func scanDeposit(scanner interface{ Scan(dest ...any) error }) (models.Deposit, error) {
	var d models.Deposit
	err := scanner.Scan(&d.ID, &d.Institution, &d.Type, &d.PrincipalMinor, &d.MonthlyInstallmentMinor, &d.AnnualRateBps, &d.CompoundingPerYear, &d.StartDate, &d.MaturityDate, &d.Currency, &d.CreatedAt, &d.UpdatedAt)
	return d, err
}

const depositCols = `id, institution, type, principal_minor, monthly_installment_minor, annual_rate_bps, compounding_per_year, start_date, maturity_date, currency, created_at, updated_at`

func (s *SQLite) ListDeposits(ctx context.Context) ([]models.Deposit, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+depositCols+` FROM deposits ORDER BY maturity_date`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Deposit
	for rows.Next() {
		d, err := scanDeposit(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	if out == nil {
		out = []models.Deposit{}
	}
	return out, rows.Err()
}

func (s *SQLite) GetDeposit(ctx context.Context, id string) (models.Deposit, error) {
	return scanDeposit(s.db.QueryRowContext(ctx, `SELECT `+depositCols+` FROM deposits WHERE id = ?`, id))
}

func (s *SQLite) CreateDeposit(ctx context.Context, d models.Deposit) (models.Deposit, error) {
	if d.ID == "" {
		d.ID = newID()
	}
	if d.Currency == "" {
		d.Currency = "INR"
	}
	if d.CompoundingPerYear == 0 {
		d.CompoundingPerYear = 4
	}
	ts := nowStamp()
	d.CreatedAt, d.UpdatedAt = ts, ts
	_, err := s.db.ExecContext(ctx, `INSERT INTO deposits (`+depositCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		d.ID, d.Institution, d.Type, d.PrincipalMinor, d.MonthlyInstallmentMinor, d.AnnualRateBps, d.CompoundingPerYear, d.StartDate, d.MaturityDate, d.Currency, d.CreatedAt, d.UpdatedAt)
	return d, err
}

func (s *SQLite) UpdateDeposit(ctx context.Context, d models.Deposit) (models.Deposit, error) {
	d.UpdatedAt = nowStamp()
	_, err := s.db.ExecContext(ctx, `UPDATE deposits SET institution=?, type=?, principal_minor=?, monthly_installment_minor=?, annual_rate_bps=?, compounding_per_year=?, start_date=?, maturity_date=?, currency=?, updated_at=? WHERE id=?`,
		d.Institution, d.Type, d.PrincipalMinor, d.MonthlyInstallmentMinor, d.AnnualRateBps, d.CompoundingPerYear, d.StartDate, d.MaturityDate, d.Currency, d.UpdatedAt, d.ID)
	return d, err
}

func (s *SQLite) DeleteDeposit(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM deposits WHERE id = ?`, id)
	return err
}

func scanHolding(scanner interface{ Scan(dest ...any) error }) (models.Holding, error) {
	var h models.Holding
	var latest sql.NullInt64
	err := scanner.Scan(&h.ID, &h.Broker, &h.Symbol, &h.Market, &h.Quantity, &h.AvgBuyPriceMinor, &h.Currency, &latest, &h.CreatedAt, &h.UpdatedAt)
	if latest.Valid {
		v := latest.Int64
		h.LatestPriceMinor = &v
	}
	return h, err
}

func (s *SQLite) ListHoldings(ctx context.Context) ([]models.Holding, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, broker, symbol, market, quantity, avg_buy_price_minor, currency, latest_price_minor, created_at, updated_at FROM holdings ORDER BY market, symbol`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Holding
	for rows.Next() {
		h, err := scanHolding(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	if out == nil {
		out = []models.Holding{}
	}
	return out, rows.Err()
}

func (s *SQLite) GetHolding(ctx context.Context, id string) (models.Holding, error) {
	return scanHolding(s.db.QueryRowContext(ctx, `SELECT id, broker, symbol, market, quantity, avg_buy_price_minor, currency, latest_price_minor, created_at, updated_at FROM holdings WHERE id = ?`, id))
}

func (s *SQLite) FindHolding(ctx context.Context, broker, symbol, market string) (models.Holding, error) {
	return scanHolding(s.db.QueryRowContext(ctx, `SELECT id, broker, symbol, market, quantity, avg_buy_price_minor, currency, latest_price_minor, created_at, updated_at FROM holdings WHERE broker = ? AND symbol = ? AND market = ? LIMIT 1`, broker, symbol, market))
}

func (s *SQLite) CreateHolding(ctx context.Context, h models.Holding) (models.Holding, error) {
	if h.ID == "" {
		h.ID = newID()
	}
	ts := nowStamp()
	h.CreatedAt, h.UpdatedAt = ts, ts
	_, err := s.db.ExecContext(ctx, `INSERT INTO holdings (id, broker, symbol, market, quantity, avg_buy_price_minor, currency, latest_price_minor, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?)`,
		h.ID, h.Broker, h.Symbol, h.Market, h.Quantity, h.AvgBuyPriceMinor, h.Currency, h.LatestPriceMinor, h.CreatedAt, h.UpdatedAt)
	return h, err
}

func (s *SQLite) UpdateHolding(ctx context.Context, h models.Holding) (models.Holding, error) {
	h.UpdatedAt = nowStamp()
	_, err := s.db.ExecContext(ctx, `UPDATE holdings SET broker=?, symbol=?, market=?, quantity=?, avg_buy_price_minor=?, currency=?, latest_price_minor=?, updated_at=? WHERE id=?`,
		h.Broker, h.Symbol, h.Market, h.Quantity, h.AvgBuyPriceMinor, h.Currency, h.LatestPriceMinor, h.UpdatedAt, h.ID)
	return h, err
}

func (s *SQLite) DeleteHolding(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM holdings WHERE id = ?`, id)
	return err
}

func (s *SQLite) GetFXRate(ctx context.Context, pair string) (models.FXRate, error) {
	var r models.FXRate
	err := s.db.QueryRowContext(ctx, `SELECT pair, rate_micros, as_of FROM fx_rates WHERE pair = ?`, pair).Scan(&r.Pair, &r.RateMicros, &r.AsOf)
	return r, err
}

func (s *SQLite) PutFXRate(ctx context.Context, r models.FXRate) (models.FXRate, error) {
	if r.Pair == "" {
		r.Pair = "USDINR"
	}
	if r.AsOf == "" {
		r.AsOf = clock.FormatDate(clock.Today())
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO fx_rates (pair, rate_micros, as_of) VALUES (?,?,?)
		ON CONFLICT(pair) DO UPDATE SET rate_micros=excluded.rate_micros, as_of=excluded.as_of`, r.Pair, r.RateMicros, r.AsOf)
	return r, err
}

func (s *SQLite) PutSecret(ctx context.Context, name string, plaintext []byte) error {
	if s.box == nil {
		return fmt.Errorf("secret box not configured")
	}
	sealed, err := s.box.Seal(plaintext)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO secrets (name, ciphertext, updated_at) VALUES (?,?,?)
		ON CONFLICT(name) DO UPDATE SET ciphertext=excluded.ciphertext, updated_at=excluded.updated_at`,
		name, sealed, nowStamp())
	return err
}

func (s *SQLite) GetSecret(ctx context.Context, name string) ([]byte, error) {
	if s.box == nil {
		return nil, fmt.Errorf("secret box not configured")
	}
	var sealed []byte
	err := s.db.QueryRowContext(ctx, `SELECT ciphertext FROM secrets WHERE name = ?`, name).Scan(&sealed)
	if err != nil {
		return nil, err
	}
	return s.box.Open(sealed)
}

func (s *SQLite) HasSecret(ctx context.Context, name string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM secrets WHERE name = ?`, name).Scan(&n)
	return n > 0, err
}

func (s *SQLite) DeleteSecret(ctx context.Context, name string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM secrets WHERE name = ?`, name)
	return err
}

func (s *SQLite) HasImportFingerprint(ctx context.Context, fingerprint string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM import_fingerprints WHERE fingerprint = ?`, fingerprint).Scan(&n)
	return n > 0, err
}

func (s *SQLite) PutImportFingerprint(ctx context.Context, fingerprint, transactionID string) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO import_fingerprints (fingerprint, transaction_id, created_at) VALUES (?,?,?)`,
		fingerprint, transactionID, nowStamp())
	return err
}

func (s *SQLite) PutQuoteCache(ctx context.Context, symbol string, priceMinor int64, currency, asOf string) error {
	if asOf == "" {
		asOf = clock.Now().Format(time.RFC3339)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO quote_cache (symbol, price_minor, currency, as_of) VALUES (?,?,?,?)
		ON CONFLICT(symbol) DO UPDATE SET price_minor=excluded.price_minor, currency=excluded.currency, as_of=excluded.as_of`,
		symbol, priceMinor, currency, asOf)
	return err
}

func (s *SQLite) GetQuoteCache(ctx context.Context, symbol string) (int64, string, string, error) {
	var price int64
	var currency, asOf string
	err := s.db.QueryRowContext(ctx, `SELECT price_minor, currency, as_of FROM quote_cache WHERE symbol = ?`, symbol).Scan(&price, &currency, &asOf)
	return price, currency, asOf, err
}

func (s *SQLite) Reset(ctx context.Context) error {
	tables := []string{"commitment_payments", "checkin_balances", "checkins", "transactions", "floor_changes", "commitments", "savings_goals", "deposits", "holdings", "accounts", "import_fingerprints", "quote_cache"}
	for _, t := range tables {
		if _, err := s.db.ExecContext(ctx, "DELETE FROM "+t); err != nil {
			return err
		}
	}
	_, err := s.db.ExecContext(ctx, `UPDATE settings SET payday_day = 30, current_floor_minor = 0 WHERE id = 1`)
	return err
}
