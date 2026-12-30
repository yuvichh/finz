package store

import (
	"context"
	"fmt"
	"time"

	"finz/internal/clock"
	"finz/internal/db"
	"finz/internal/models"
	"finz/internal/secrets"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

type Postgres struct {
	pool *pgxpool.Pool
	q    *db.Queries
	box  *secrets.Box
}

func OpenPostgres(ctx context.Context, databaseURL, secretDir string, requireEnvSecret bool) (*Postgres, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	if cfg.ConnConfig.ConnectTimeout == 0 {
		cfg.ConnConfig.ConnectTimeout = 10 * time.Second
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	sqlDB := stdlib.OpenDBFromPool(pool)
	if err := Migrate(sqlDB); err != nil {
		_ = sqlDB.Close()
		pool.Close()
		return nil, err
	}
	_ = sqlDB.Close()
	box, err := secrets.Load(secretDir, requireEnvSecret)
	if err != nil {
		pool.Close()
		return nil, err
	}
	return &Postgres{pool: pool, q: db.New(pool), box: box}, nil
}

func (s *Postgres) Close() error {
	s.pool.Close()
	return nil
}

func (s *Postgres) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *Postgres) GetSettings(ctx context.Context) (models.Settings, error) {
	row, err := s.q.GetSettings(ctx)
	if err != nil {
		return models.Settings{}, err
	}
	return models.Settings{PaydayDay: int(row.PaydayDay), Timezone: row.Timezone, CurrentFloorMinor: row.CurrentFloorMinor}, nil
}

func (s *Postgres) UpdateSettings(ctx context.Context, paydayDay *int, floorMinor *int64) (models.Settings, error) {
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
	row, err := s.q.UpdateSettings(ctx, db.UpdateSettingsParams{PaydayDay: int32(cur.PaydayDay), CurrentFloorMinor: cur.CurrentFloorMinor})
	if err != nil {
		return cur, err
	}
	return models.Settings{PaydayDay: int(row.PaydayDay), Timezone: row.Timezone, CurrentFloorMinor: row.CurrentFloorMinor}, nil
}

func (s *Postgres) ListAccounts(ctx context.Context) ([]models.Account, error) {
	rows, err := s.q.ListAccounts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]models.Account, 0, len(rows))
	for _, r := range rows {
		out = append(out, accountFromRow(r.ID, r.Name, r.Type, r.Institution, r.Currency, r.BalanceMinor, r.IncludeInSafeToSpend, r.StatementDay, r.DueDay, r.Notes, r.CreatedAt, r.UpdatedAt))
	}
	return out, nil
}

func (s *Postgres) GetAccount(ctx context.Context, id string) (models.Account, error) {
	r, err := s.q.GetAccount(ctx, id)
	if err != nil {
		return models.Account{}, err
	}
	return accountFromRow(r.ID, r.Name, r.Type, r.Institution, r.Currency, r.BalanceMinor, r.IncludeInSafeToSpend, r.StatementDay, r.DueDay, r.Notes, r.CreatedAt, r.UpdatedAt), nil
}

func (s *Postgres) CreateAccount(ctx context.Context, a models.Account) (models.Account, error) {
	if a.ID == "" {
		a.ID = newID()
	}
	if a.Currency == "" {
		a.Currency = "INR"
	}
	ts := now()
	r, err := s.q.CreateAccount(ctx, db.CreateAccountParams{
		ID: a.ID, Name: a.Name, Type: string(a.Type), Institution: a.Institution, Currency: a.Currency,
		BalanceMinor: a.BalanceMinor, IncludeInSafeToSpend: a.IncludeInSafeToSpend,
		StatementDay: int32Ptr(a.StatementDay), DueDay: int32Ptr(a.DueDay), Notes: a.Notes,
		CreatedAt: ts, UpdatedAt: ts,
	})
	if err != nil {
		return a, err
	}
	return accountFromRow(r.ID, r.Name, r.Type, r.Institution, r.Currency, r.BalanceMinor, r.IncludeInSafeToSpend, r.StatementDay, r.DueDay, r.Notes, r.CreatedAt, r.UpdatedAt), nil
}

func (s *Postgres) UpdateAccount(ctx context.Context, a models.Account) (models.Account, error) {
	r, err := s.q.UpdateAccount(ctx, db.UpdateAccountParams{
		ID: a.ID, Name: a.Name, Type: string(a.Type), Institution: a.Institution, Currency: a.Currency,
		BalanceMinor: a.BalanceMinor, IncludeInSafeToSpend: a.IncludeInSafeToSpend,
		StatementDay: int32Ptr(a.StatementDay), DueDay: int32Ptr(a.DueDay), Notes: a.Notes, UpdatedAt: now(),
	})
	if err != nil {
		return a, err
	}
	return accountFromRow(r.ID, r.Name, r.Type, r.Institution, r.Currency, r.BalanceMinor, r.IncludeInSafeToSpend, r.StatementDay, r.DueDay, r.Notes, r.CreatedAt, r.UpdatedAt), nil
}

func (s *Postgres) DeleteAccount(ctx context.Context, id string) error {
	return s.q.DeleteAccount(ctx, id)
}

func (s *Postgres) SetAccountBalance(ctx context.Context, id string, balance int64) error {
	return s.q.SetAccountBalance(ctx, db.SetAccountBalanceParams{ID: id, BalanceMinor: balance, UpdatedAt: now()})
}

func txnFromRow(id, accountID string, amount int64, typ, category, note string, occurredOn, createdAt, updatedAt time.Time, clientID *string) models.Transaction {
	return models.Transaction{
		ID: id, AccountID: accountID, AmountMinor: amount, Type: models.TxnType(typ), Category: category, Note: note,
		OccurredOn: formatDate(occurredOn), ClientID: strVal(clientID), CreatedAt: formatTime(createdAt), UpdatedAt: formatTime(updatedAt),
	}
}

func (s *Postgres) ListTransactions(ctx context.Context, f models.TransactionFilter) ([]models.Transaction, error) {
	params := db.ListTransactionsParams{
		Month: optionalText(f.Month), AccountID: optionalText(f.AccountID), Category: optionalText(f.Category),
		Type: optionalText(f.Type), Query: optionalText(f.Query),
	}
	if f.Limit > 0 {
		n := int32(f.Limit)
		params.LimitCount = &n
	}
	rows, err := s.q.ListTransactions(ctx, params)
	if err != nil {
		return nil, err
	}
	out := make([]models.Transaction, 0, len(rows))
	for _, r := range rows {
		out = append(out, txnFromRow(r.ID, r.AccountID, r.AmountMinor, r.Type, r.Category, r.Note, r.OccurredOn, r.CreatedAt, r.UpdatedAt, r.ClientID))
	}
	return out, nil
}

func (s *Postgres) GetTransaction(ctx context.Context, id string) (models.Transaction, error) {
	r, err := s.q.GetTransaction(ctx, id)
	if err != nil {
		return models.Transaction{}, err
	}
	return txnFromRow(r.ID, r.AccountID, r.AmountMinor, r.Type, r.Category, r.Note, r.OccurredOn, r.CreatedAt, r.UpdatedAt, r.ClientID), nil
}

func (s *Postgres) GetTransactionByClientID(ctx context.Context, clientID string) (models.Transaction, error) {
	r, err := s.q.GetTransactionByClientID(ctx, strPtr(clientID))
	if err != nil {
		return models.Transaction{}, err
	}
	return txnFromRow(r.ID, r.AccountID, r.AmountMinor, r.Type, r.Category, r.Note, r.OccurredOn, r.CreatedAt, r.UpdatedAt, r.ClientID), nil
}

func (s *Postgres) CreateTransaction(ctx context.Context, t models.Transaction) (models.Transaction, error) {
	if t.ID == "" {
		t.ID = newID()
	}
	occurred, err := parseDate(t.OccurredOn)
	if err != nil {
		return t, err
	}
	ts := now()
	r, err := s.q.CreateTransaction(ctx, db.CreateTransactionParams{
		ID: t.ID, AccountID: t.AccountID, AmountMinor: t.AmountMinor, Type: string(t.Type), Category: t.Category, Note: t.Note,
		OccurredOn: occurred, CreatedAt: ts, UpdatedAt: ts, ClientID: strPtr(t.ClientID),
	})
	if err != nil {
		return t, err
	}
	return txnFromRow(r.ID, r.AccountID, r.AmountMinor, r.Type, r.Category, r.Note, r.OccurredOn, r.CreatedAt, r.UpdatedAt, r.ClientID), nil
}

func (s *Postgres) UpdateTransaction(ctx context.Context, t models.Transaction) (models.Transaction, error) {
	occurred, err := parseDate(t.OccurredOn)
	if err != nil {
		return t, err
	}
	r, err := s.q.UpdateTransaction(ctx, db.UpdateTransactionParams{
		ID: t.ID, AccountID: t.AccountID, AmountMinor: t.AmountMinor, Type: string(t.Type), Category: t.Category, Note: t.Note,
		OccurredOn: occurred, UpdatedAt: now(),
	})
	if err != nil {
		return t, err
	}
	return txnFromRow(r.ID, r.AccountID, r.AmountMinor, r.Type, r.Category, r.Note, r.OccurredOn, r.CreatedAt, r.UpdatedAt, r.ClientID), nil
}

func (s *Postgres) DeleteTransaction(ctx context.Context, id string) error {
	return s.q.DeleteTransaction(ctx, id)
}

func (s *Postgres) SumTransactionsSince(ctx context.Context, accountID, sinceDate, sinceTime string) (int64, int64, int64, error) {
	since, err := parseDate(sinceDate)
	if err != nil {
		return 0, 0, 0, err
	}
	var spend, income, net int64
	if sinceTime == "" {
		rows, err := s.q.ListTransactionAmountsAfterDate(ctx, db.ListTransactionAmountsAfterDateParams{AccountID: accountID, OccurredOn: since})
		if err != nil {
			return 0, 0, 0, err
		}
		for _, r := range rows {
			net += r.AmountMinor
			switch models.TxnType(r.Type) {
			case models.TxnExpense:
				if r.AmountMinor < 0 {
					spend += -r.AmountMinor
				}
			case models.TxnIncome:
				if r.AmountMinor > 0 {
					income += r.AmountMinor
				}
			}
		}
		return spend, income, net, nil
	}
	ts, err := parseTime(sinceTime)
	if err != nil {
		return 0, 0, 0, err
	}
	rows, err := s.q.ListTransactionAmountsSince(ctx, db.ListTransactionAmountsSinceParams{
		AccountID: accountID, OccurredOn: since, OccurredOn_2: since, CreatedAt: ts,
	})
	if err != nil {
		return 0, 0, 0, err
	}
	for _, r := range rows {
		net += r.AmountMinor
		switch models.TxnType(r.Type) {
		case models.TxnExpense:
			if r.AmountMinor < 0 {
				spend += -r.AmountMinor
			}
		case models.TxnIncome:
			if r.AmountMinor > 0 {
				income += r.AmountMinor
			}
		}
	}
	return spend, income, net, nil
}

func (s *Postgres) ListFloorChanges(ctx context.Context) ([]models.FloorChange, error) {
	rows, err := s.q.ListFloorChanges(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]models.FloorChange, 0, len(rows))
	for _, r := range rows {
		out = append(out, models.FloorChange{
			ID: r.ID, Date: formatDate(r.Date), PreviousAmountMinor: r.PreviousAmountMinor, NewAmountMinor: r.NewAmountMinor,
			Reason: r.Reason, CreatedAt: formatTime(r.CreatedAt),
		})
	}
	return out, nil
}

func (s *Postgres) CreateFloorChange(ctx context.Context, c models.FloorChange) (models.FloorChange, error) {
	if c.ID == "" {
		c.ID = newID()
	}
	d, err := parseDate(c.Date)
	if err != nil {
		return c, err
	}
	r, err := s.q.CreateFloorChange(ctx, db.CreateFloorChangeParams{
		ID: c.ID, Date: d, PreviousAmountMinor: c.PreviousAmountMinor, NewAmountMinor: c.NewAmountMinor, Reason: c.Reason, CreatedAt: now(),
	})
	if err != nil {
		return c, err
	}
	return models.FloorChange{
		ID: r.ID, Date: formatDate(r.Date), PreviousAmountMinor: r.PreviousAmountMinor, NewAmountMinor: r.NewAmountMinor,
		Reason: r.Reason, CreatedAt: formatTime(r.CreatedAt),
	}, nil
}

func (s *Postgres) LatestCheckin(ctx context.Context) (*models.Checkin, error) {
	r, err := s.q.LatestCheckin(ctx)
	if IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &models.Checkin{ID: r.ID, CheckedAt: formatTime(r.CheckedAt), Notes: r.Notes}, nil
}

func (s *Postgres) LatestCheckinForAccount(ctx context.Context, accountID string) (*models.Checkin, *models.CheckinBalance, error) {
	r, err := s.q.LatestCheckinForAccount(ctx, accountID)
	if IsNotFound(err) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	return &models.Checkin{ID: r.ID, CheckedAt: formatTime(r.CheckedAt), Notes: r.Notes},
		&models.CheckinBalance{AccountID: r.AccountID, ReportedBalanceMinor: r.ReportedBalanceMinor}, nil
}

func (s *Postgres) CreateCheckin(ctx context.Context, c models.Checkin) (models.Checkin, error) {
	if c.ID == "" {
		c.ID = newID()
	}
	checkedAt := now()
	if c.CheckedAt != "" {
		parsed, err := parseTime(c.CheckedAt)
		if err != nil {
			return c, err
		}
		checkedAt = parsed
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return c, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)
	row, err := q.CreateCheckin(ctx, db.CreateCheckinParams{ID: c.ID, CheckedAt: checkedAt, Notes: c.Notes})
	if err != nil {
		return c, err
	}
	for _, b := range c.Balances {
		if err := q.CreateCheckinBalance(ctx, db.CreateCheckinBalanceParams{CheckinID: c.ID, AccountID: b.AccountID, ReportedBalanceMinor: b.ReportedBalanceMinor}); err != nil {
			return c, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return c, err
	}
	c.CheckedAt = formatTime(row.CheckedAt)
	return c, nil
}

func commitmentFrom(
	id, name, kind string, amount int64, dueDay int32, remaining *int32, accountID *string, category string, active bool, createdAt, updatedAt time.Time, paid bool,
) models.Commitment {
	c := models.Commitment{
		ID: id, Name: name, Kind: models.CommitmentKind(kind), AmountMinor: amount, DueDay: int(dueDay),
		RemainingInstallments: intPtr(remaining), AccountID: strVal(accountID), Category: category, Active: active,
		PaidThisMonth: paid, CreatedAt: formatTime(createdAt), UpdatedAt: formatTime(updatedAt),
	}
	return c
}

func (s *Postgres) ListCommitments(ctx context.Context, month string) ([]models.Commitment, error) {
	rows, err := s.q.ListCommitments(ctx, month)
	if err != nil {
		return nil, err
	}
	out := make([]models.Commitment, 0, len(rows))
	for _, r := range rows {
		out = append(out, commitmentFrom(r.ID, r.Name, r.Kind, r.AmountMinor, r.DueDay, r.RemainingInstallments, r.AccountID, r.Category, r.Active, r.CreatedAt, r.UpdatedAt, r.PaidThisMonth))
	}
	return out, nil
}

func (s *Postgres) GetCommitment(ctx context.Context, id string) (models.Commitment, error) {
	r, err := s.q.GetCommitment(ctx, id)
	if err != nil {
		return models.Commitment{}, err
	}
	return commitmentFrom(r.ID, r.Name, r.Kind, r.AmountMinor, r.DueDay, r.RemainingInstallments, r.AccountID, r.Category, r.Active, r.CreatedAt, r.UpdatedAt, false), nil
}

func (s *Postgres) CreateCommitment(ctx context.Context, c models.Commitment) (models.Commitment, error) {
	if c.ID == "" {
		c.ID = newID()
	}
	if !c.Active {
		c.Active = true
	}
	ts := now()
	r, err := s.q.CreateCommitment(ctx, db.CreateCommitmentParams{
		ID: c.ID, Name: c.Name, Kind: string(c.Kind), AmountMinor: c.AmountMinor, DueDay: int32(c.DueDay),
		RemainingInstallments: int32Ptr(c.RemainingInstallments), AccountID: strPtr(c.AccountID), Category: c.Category, Active: c.Active,
		CreatedAt: ts, UpdatedAt: ts,
	})
	if err != nil {
		return c, err
	}
	return commitmentFrom(r.ID, r.Name, r.Kind, r.AmountMinor, r.DueDay, r.RemainingInstallments, r.AccountID, r.Category, r.Active, r.CreatedAt, r.UpdatedAt, false), nil
}

func (s *Postgres) UpdateCommitment(ctx context.Context, c models.Commitment) (models.Commitment, error) {
	r, err := s.q.UpdateCommitment(ctx, db.UpdateCommitmentParams{
		ID: c.ID, Name: c.Name, Kind: string(c.Kind), AmountMinor: c.AmountMinor, DueDay: int32(c.DueDay),
		RemainingInstallments: int32Ptr(c.RemainingInstallments), AccountID: strPtr(c.AccountID), Category: c.Category, Active: c.Active, UpdatedAt: now(),
	})
	if err != nil {
		return c, err
	}
	return commitmentFrom(r.ID, r.Name, r.Kind, r.AmountMinor, r.DueDay, r.RemainingInstallments, r.AccountID, r.Category, r.Active, r.CreatedAt, r.UpdatedAt, c.PaidThisMonth), nil
}

func (s *Postgres) DeleteCommitment(ctx context.Context, id string) error {
	return s.q.DeleteCommitment(ctx, id)
}

func (s *Postgres) SetCommitmentPaid(ctx context.Context, id, month string, paid bool, txnID string) error {
	var paidAt *time.Time
	if paid {
		t := now()
		paidAt = &t
	}
	return s.q.UpsertCommitmentPayment(ctx, db.UpsertCommitmentPaymentParams{
		CommitmentID: id, Month: month, Paid: paid, PaidAt: timestamptzOrNil(paidAt), TransactionID: strPtr(txnID),
	})
}

func goalFrom(id, name string, target, saved int64, targetDate, createdAt, updatedAt string, monthly int64) models.SavingsGoal {
	return models.SavingsGoal{
		ID: id, Name: name, TargetAmountMinor: target, CurrentSavedMinor: saved, TargetDate: targetDate,
		MonthlyContributionMinor: monthly, CreatedAt: createdAt, UpdatedAt: updatedAt,
	}
}

func (s *Postgres) ListSavingsGoals(ctx context.Context) ([]models.SavingsGoal, error) {
	rows, err := s.q.ListSavingsGoals(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]models.SavingsGoal, 0, len(rows))
	for _, r := range rows {
		out = append(out, goalFrom(r.ID, r.Name, r.TargetAmountMinor, r.CurrentSavedMinor, formatPgDate(r.TargetDate), formatTime(r.CreatedAt), formatTime(r.UpdatedAt), r.MonthlyContributionMinor))
	}
	return out, nil
}

func (s *Postgres) GetSavingsGoal(ctx context.Context, id string) (models.SavingsGoal, error) {
	r, err := s.q.GetSavingsGoal(ctx, id)
	if err != nil {
		return models.SavingsGoal{}, err
	}
	return goalFrom(r.ID, r.Name, r.TargetAmountMinor, r.CurrentSavedMinor, formatPgDate(r.TargetDate), formatTime(r.CreatedAt), formatTime(r.UpdatedAt), r.MonthlyContributionMinor), nil
}

func (s *Postgres) CreateSavingsGoal(ctx context.Context, g models.SavingsGoal) (models.SavingsGoal, error) {
	if g.ID == "" {
		g.ID = newID()
	}
	ts := now()
	r, err := s.q.CreateSavingsGoal(ctx, db.CreateSavingsGoalParams{
		ID: g.ID, Name: g.Name, TargetAmountMinor: g.TargetAmountMinor, CurrentSavedMinor: g.CurrentSavedMinor,
		TargetDate: dateOrNil(g.TargetDate), MonthlyContributionMinor: g.MonthlyContributionMinor, CreatedAt: ts, UpdatedAt: ts,
	})
	if err != nil {
		return g, err
	}
	return goalFrom(r.ID, r.Name, r.TargetAmountMinor, r.CurrentSavedMinor, formatPgDate(r.TargetDate), formatTime(r.CreatedAt), formatTime(r.UpdatedAt), r.MonthlyContributionMinor), nil
}

func (s *Postgres) UpdateSavingsGoal(ctx context.Context, g models.SavingsGoal) (models.SavingsGoal, error) {
	r, err := s.q.UpdateSavingsGoal(ctx, db.UpdateSavingsGoalParams{
		ID: g.ID, Name: g.Name, TargetAmountMinor: g.TargetAmountMinor, CurrentSavedMinor: g.CurrentSavedMinor,
		TargetDate: dateOrNil(g.TargetDate), MonthlyContributionMinor: g.MonthlyContributionMinor, UpdatedAt: now(),
	})
	if err != nil {
		return g, err
	}
	return goalFrom(r.ID, r.Name, r.TargetAmountMinor, r.CurrentSavedMinor, formatPgDate(r.TargetDate), formatTime(r.CreatedAt), formatTime(r.UpdatedAt), r.MonthlyContributionMinor), nil
}

func (s *Postgres) ContributeSavingsGoal(ctx context.Context, id string, amountMinor int64) (models.SavingsGoal, error) {
	r, err := s.q.ContributeSavingsGoal(ctx, db.ContributeSavingsGoalParams{ID: id, CurrentSavedMinor: amountMinor, UpdatedAt: now()})
	if err != nil {
		return models.SavingsGoal{}, err
	}
	return goalFrom(r.ID, r.Name, r.TargetAmountMinor, r.CurrentSavedMinor, formatPgDate(r.TargetDate), formatTime(r.CreatedAt), formatTime(r.UpdatedAt), r.MonthlyContributionMinor), nil
}

func (s *Postgres) DeleteSavingsGoal(ctx context.Context, id string) error {
	return s.q.DeleteSavingsGoal(ctx, id)
}

func depositFrom(id, institution, typ string, principal, monthly int64, rate, compounding int32, start, maturity time.Time, currency, status string, closedOn pgtype.Date, closedValue *int64, createdAt, updatedAt time.Time) models.Deposit {
	if status == "" {
		status = "open"
	}
	return models.Deposit{
		ID: id, Institution: institution, Type: models.DepositType(typ), PrincipalMinor: principal, MonthlyInstallmentMinor: monthly,
		AnnualRateBps: int(rate), CompoundingPerYear: int(compounding), StartDate: formatDate(start), MaturityDate: formatDate(maturity),
		Currency: currency, Status: status, ClosedOn: formatPgDate(closedOn), ClosedValueMinor: closedValue,
		CreatedAt: formatTime(createdAt), UpdatedAt: formatTime(updatedAt),
	}
}

func (s *Postgres) ListDeposits(ctx context.Context) ([]models.Deposit, error) {
	rows, err := s.q.ListDeposits(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]models.Deposit, 0, len(rows))
	for _, r := range rows {
		out = append(out, depositFrom(r.ID, r.Institution, r.Type, r.PrincipalMinor, r.MonthlyInstallmentMinor, r.AnnualRateBps, r.CompoundingPerYear, r.StartDate, r.MaturityDate, r.Currency, r.Status, r.ClosedOn, r.ClosedValueMinor, r.CreatedAt, r.UpdatedAt))
	}
	return out, nil
}

func (s *Postgres) GetDeposit(ctx context.Context, id string) (models.Deposit, error) {
	r, err := s.q.GetDeposit(ctx, id)
	if err != nil {
		return models.Deposit{}, err
	}
	return depositFrom(r.ID, r.Institution, r.Type, r.PrincipalMinor, r.MonthlyInstallmentMinor, r.AnnualRateBps, r.CompoundingPerYear, r.StartDate, r.MaturityDate, r.Currency, r.Status, r.ClosedOn, r.ClosedValueMinor, r.CreatedAt, r.UpdatedAt), nil
}

func (s *Postgres) CreateDeposit(ctx context.Context, d models.Deposit) (models.Deposit, error) {
	if d.ID == "" {
		d.ID = newID()
	}
	if d.Currency == "" {
		d.Currency = "INR"
	}
	if d.CompoundingPerYear == 0 {
		d.CompoundingPerYear = 4
	}
	if d.Status == "" {
		d.Status = "open"
	}
	start, err := parseDate(d.StartDate)
	if err != nil {
		return d, err
	}
	maturity, err := parseDate(d.MaturityDate)
	if err != nil {
		return d, err
	}
	ts := now()
	r, err := s.q.CreateDeposit(ctx, db.CreateDepositParams{
		ID: d.ID, Institution: d.Institution, Type: string(d.Type), PrincipalMinor: d.PrincipalMinor, MonthlyInstallmentMinor: d.MonthlyInstallmentMinor,
		AnnualRateBps: int32(d.AnnualRateBps), CompoundingPerYear: int32(d.CompoundingPerYear), StartDate: start, MaturityDate: maturity, Currency: d.Currency,
		Status: d.Status, ClosedOn: dateOrNil(d.ClosedOn), ClosedValueMinor: d.ClosedValueMinor,
		CreatedAt: ts, UpdatedAt: ts,
	})
	if err != nil {
		return d, err
	}
	return depositFrom(r.ID, r.Institution, r.Type, r.PrincipalMinor, r.MonthlyInstallmentMinor, r.AnnualRateBps, r.CompoundingPerYear, r.StartDate, r.MaturityDate, r.Currency, r.Status, r.ClosedOn, r.ClosedValueMinor, r.CreatedAt, r.UpdatedAt), nil
}

func (s *Postgres) UpdateDeposit(ctx context.Context, d models.Deposit) (models.Deposit, error) {
	if d.Status == "" {
		d.Status = "open"
	}
	start, err := parseDate(d.StartDate)
	if err != nil {
		return d, err
	}
	maturity, err := parseDate(d.MaturityDate)
	if err != nil {
		return d, err
	}
	r, err := s.q.UpdateDeposit(ctx, db.UpdateDepositParams{
		ID: d.ID, Institution: d.Institution, Type: string(d.Type), PrincipalMinor: d.PrincipalMinor, MonthlyInstallmentMinor: d.MonthlyInstallmentMinor,
		AnnualRateBps: int32(d.AnnualRateBps), CompoundingPerYear: int32(d.CompoundingPerYear), StartDate: start, MaturityDate: maturity, Currency: d.Currency,
		Status: d.Status, ClosedOn: dateOrNil(d.ClosedOn), ClosedValueMinor: d.ClosedValueMinor, UpdatedAt: now(),
	})
	if err != nil {
		return d, err
	}
	return depositFrom(r.ID, r.Institution, r.Type, r.PrincipalMinor, r.MonthlyInstallmentMinor, r.AnnualRateBps, r.CompoundingPerYear, r.StartDate, r.MaturityDate, r.Currency, r.Status, r.ClosedOn, r.ClosedValueMinor, r.CreatedAt, r.UpdatedAt), nil
}

func (s *Postgres) DeleteDeposit(ctx context.Context, id string) error {
	return s.q.DeleteDeposit(ctx, id)
}

func holdingFrom(id, broker, symbol, market string, qty float64, avg int64, currency string, latest *int64, createdAt, updatedAt time.Time) models.Holding {
	return models.Holding{
		ID: id, Broker: broker, Symbol: symbol, Market: market, Quantity: qty, AvgBuyPriceMinor: avg, Currency: currency,
		LatestPriceMinor: latest, CreatedAt: formatTime(createdAt), UpdatedAt: formatTime(updatedAt),
	}
}

func (s *Postgres) ListHoldings(ctx context.Context) ([]models.Holding, error) {
	rows, err := s.q.ListHoldings(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]models.Holding, 0, len(rows))
	for _, r := range rows {
		out = append(out, holdingFrom(r.ID, r.Broker, r.Symbol, r.Market, r.Quantity, r.AvgBuyPriceMinor, r.Currency, r.LatestPriceMinor, r.CreatedAt, r.UpdatedAt))
	}
	return out, nil
}

func (s *Postgres) GetHolding(ctx context.Context, id string) (models.Holding, error) {
	r, err := s.q.GetHolding(ctx, id)
	if err != nil {
		return models.Holding{}, err
	}
	return holdingFrom(r.ID, r.Broker, r.Symbol, r.Market, r.Quantity, r.AvgBuyPriceMinor, r.Currency, r.LatestPriceMinor, r.CreatedAt, r.UpdatedAt), nil
}

func (s *Postgres) FindHolding(ctx context.Context, broker, symbol, market string) (models.Holding, error) {
	r, err := s.q.FindHolding(ctx, db.FindHoldingParams{Broker: broker, Symbol: symbol, Market: market})
	if err != nil {
		return models.Holding{}, err
	}
	return holdingFrom(r.ID, r.Broker, r.Symbol, r.Market, r.Quantity, r.AvgBuyPriceMinor, r.Currency, r.LatestPriceMinor, r.CreatedAt, r.UpdatedAt), nil
}

func (s *Postgres) CreateHolding(ctx context.Context, h models.Holding) (models.Holding, error) {
	if h.ID == "" {
		h.ID = newID()
	}
	ts := now()
	r, err := s.q.CreateHolding(ctx, db.CreateHoldingParams{
		ID: h.ID, Broker: h.Broker, Symbol: h.Symbol, Market: h.Market, Quantity: h.Quantity, AvgBuyPriceMinor: h.AvgBuyPriceMinor,
		Currency: h.Currency, LatestPriceMinor: h.LatestPriceMinor, CreatedAt: ts, UpdatedAt: ts,
	})
	if err != nil {
		return h, err
	}
	return holdingFrom(r.ID, r.Broker, r.Symbol, r.Market, r.Quantity, r.AvgBuyPriceMinor, r.Currency, r.LatestPriceMinor, r.CreatedAt, r.UpdatedAt), nil
}

func (s *Postgres) UpdateHolding(ctx context.Context, h models.Holding) (models.Holding, error) {
	r, err := s.q.UpdateHolding(ctx, db.UpdateHoldingParams{
		ID: h.ID, Broker: h.Broker, Symbol: h.Symbol, Market: h.Market, Quantity: h.Quantity, AvgBuyPriceMinor: h.AvgBuyPriceMinor,
		Currency: h.Currency, LatestPriceMinor: h.LatestPriceMinor, UpdatedAt: now(),
	})
	if err != nil {
		return h, err
	}
	return holdingFrom(r.ID, r.Broker, r.Symbol, r.Market, r.Quantity, r.AvgBuyPriceMinor, r.Currency, r.LatestPriceMinor, r.CreatedAt, r.UpdatedAt), nil
}

func (s *Postgres) DeleteHolding(ctx context.Context, id string) error {
	return s.q.DeleteHolding(ctx, id)
}

func (s *Postgres) GetFXRate(ctx context.Context, pair string) (models.FXRate, error) {
	r, err := s.q.GetFXRate(ctx, pair)
	if err != nil {
		return models.FXRate{}, err
	}
	return models.FXRate{Pair: r.Pair, RateMicros: r.RateMicros, AsOf: formatDate(r.AsOf)}, nil
}

func (s *Postgres) PutFXRate(ctx context.Context, r models.FXRate) (models.FXRate, error) {
	if r.Pair == "" {
		r.Pair = "USDINR"
	}
	if r.AsOf == "" {
		r.AsOf = clock.FormatDate(clock.Today())
	}
	asOf, err := parseDate(r.AsOf)
	if err != nil {
		return r, err
	}
	saved, err := s.q.PutFXRate(ctx, db.PutFXRateParams{Pair: r.Pair, RateMicros: r.RateMicros, AsOf: asOf})
	if err != nil {
		return r, err
	}
	return models.FXRate{Pair: saved.Pair, RateMicros: saved.RateMicros, AsOf: formatDate(saved.AsOf)}, nil
}

func (s *Postgres) PutSecret(ctx context.Context, name string, plaintext []byte) error {
	if s.box == nil {
		return fmt.Errorf("secret box not configured")
	}
	sealed, err := s.box.Seal(plaintext)
	if err != nil {
		return err
	}
	return s.q.PutBrokerCredential(ctx, db.PutBrokerCredentialParams{Name: name, Ciphertext: sealed, UpdatedAt: now()})
}

func (s *Postgres) GetSecret(ctx context.Context, name string) ([]byte, error) {
	if s.box == nil {
		return nil, fmt.Errorf("secret box not configured")
	}
	sealed, err := s.q.GetBrokerCredential(ctx, name)
	if err != nil {
		return nil, err
	}
	return s.box.Open(sealed)
}

func (s *Postgres) HasSecret(ctx context.Context, name string) (bool, error) {
	return s.q.HasBrokerCredential(ctx, name)
}

func (s *Postgres) DeleteSecret(ctx context.Context, name string) error {
	return s.q.DeleteBrokerCredential(ctx, name)
}

func (s *Postgres) HasImportFingerprint(ctx context.Context, fingerprint string) (bool, error) {
	return s.q.HasImportFingerprint(ctx, fingerprint)
}

func (s *Postgres) PutImportFingerprint(ctx context.Context, fingerprint, transactionID string) error {
	return s.q.PutImportFingerprint(ctx, db.PutImportFingerprintParams{Fingerprint: fingerprint, TransactionID: strPtr(transactionID), CreatedAt: now()})
}

func (s *Postgres) PutQuoteCache(ctx context.Context, symbol string, priceMinor int64, currency, asOf string) error {
	ts := now()
	if asOf != "" {
		if parsed, err := parseTime(asOf); err == nil {
			ts = parsed
		}
	}
	return s.q.PutQuoteCache(ctx, db.PutQuoteCacheParams{Symbol: symbol, PriceMinor: priceMinor, Currency: currency, AsOf: ts})
}

func (s *Postgres) GetQuoteCache(ctx context.Context, symbol string) (int64, string, string, error) {
	r, err := s.q.GetQuoteCache(ctx, symbol)
	if err != nil {
		return 0, "", "", err
	}
	return r.PriceMinor, r.Currency, formatTime(r.AsOf), nil
}

func (s *Postgres) Reset(ctx context.Context) error {
	if err := s.q.ResetData(ctx); err != nil {
		return err
	}
	return s.q.ResetSettings(ctx)
}

var _ Store = (*Postgres)(nil)
