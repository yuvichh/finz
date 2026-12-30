package store

import (
	"context"
	"database/sql"
	"errors"

	"finz/internal/models"

	"github.com/jackc/pgx/v5"
)

// Store is the persistence boundary backed by PostgreSQL.
type Store interface {
	Close() error
	Ping(ctx context.Context) error

	GetSettings(ctx context.Context) (models.Settings, error)
	UpdateSettings(ctx context.Context, paydayDay *int, floorMinor *int64) (models.Settings, error)

	ListAccounts(ctx context.Context) ([]models.Account, error)
	GetAccount(ctx context.Context, id string) (models.Account, error)
	CreateAccount(ctx context.Context, a models.Account) (models.Account, error)
	UpdateAccount(ctx context.Context, a models.Account) (models.Account, error)
	DeleteAccount(ctx context.Context, id string) error
	SetAccountBalance(ctx context.Context, id string, balance int64) error

	ListTransactions(ctx context.Context, f models.TransactionFilter) ([]models.Transaction, error)
	GetTransaction(ctx context.Context, id string) (models.Transaction, error)
	GetTransactionByClientID(ctx context.Context, clientID string) (models.Transaction, error)
	CreateTransaction(ctx context.Context, t models.Transaction) (models.Transaction, error)
	UpdateTransaction(ctx context.Context, t models.Transaction) (models.Transaction, error)
	DeleteTransaction(ctx context.Context, id string) error
	SumTransactionsSince(ctx context.Context, accountID, sinceDate, sinceTime string) (spendMinor, incomeMinor, netMinor int64, err error)

	ListFloorChanges(ctx context.Context) ([]models.FloorChange, error)
	CreateFloorChange(ctx context.Context, c models.FloorChange) (models.FloorChange, error)

	LatestCheckin(ctx context.Context) (*models.Checkin, error)
	LatestCheckinForAccount(ctx context.Context, accountID string) (*models.Checkin, *models.CheckinBalance, error)
	CreateCheckin(ctx context.Context, c models.Checkin) (models.Checkin, error)

	ListCommitments(ctx context.Context, month string) ([]models.Commitment, error)
	GetCommitment(ctx context.Context, id string) (models.Commitment, error)
	CreateCommitment(ctx context.Context, c models.Commitment) (models.Commitment, error)
	UpdateCommitment(ctx context.Context, c models.Commitment) (models.Commitment, error)
	DeleteCommitment(ctx context.Context, id string) error
	SetCommitmentPaid(ctx context.Context, id, month string, paid bool, txnID string) error

	ListSavingsGoals(ctx context.Context) ([]models.SavingsGoal, error)
	GetSavingsGoal(ctx context.Context, id string) (models.SavingsGoal, error)
	CreateSavingsGoal(ctx context.Context, g models.SavingsGoal) (models.SavingsGoal, error)
	UpdateSavingsGoal(ctx context.Context, g models.SavingsGoal) (models.SavingsGoal, error)
	ContributeSavingsGoal(ctx context.Context, id string, amountMinor int64) (models.SavingsGoal, error)
	DeleteSavingsGoal(ctx context.Context, id string) error

	ListDeposits(ctx context.Context) ([]models.Deposit, error)
	GetDeposit(ctx context.Context, id string) (models.Deposit, error)
	CreateDeposit(ctx context.Context, d models.Deposit) (models.Deposit, error)
	UpdateDeposit(ctx context.Context, d models.Deposit) (models.Deposit, error)
	DeleteDeposit(ctx context.Context, id string) error

	ListHoldings(ctx context.Context) ([]models.Holding, error)
	GetHolding(ctx context.Context, id string) (models.Holding, error)
	FindHolding(ctx context.Context, broker, symbol, market string) (models.Holding, error)
	CreateHolding(ctx context.Context, h models.Holding) (models.Holding, error)
	UpdateHolding(ctx context.Context, h models.Holding) (models.Holding, error)
	DeleteHolding(ctx context.Context, id string) error

	GetFXRate(ctx context.Context, pair string) (models.FXRate, error)
	PutFXRate(ctx context.Context, r models.FXRate) (models.FXRate, error)

	PutSecret(ctx context.Context, name string, plaintext []byte) error
	GetSecret(ctx context.Context, name string) ([]byte, error)
	HasSecret(ctx context.Context, name string) (bool, error)
	DeleteSecret(ctx context.Context, name string) error

	HasImportFingerprint(ctx context.Context, fingerprint string) (bool, error)
	PutImportFingerprint(ctx context.Context, fingerprint, transactionID string) error

	PutQuoteCache(ctx context.Context, symbol string, priceMinor int64, currency, asOf string) error
	GetQuoteCache(ctx context.Context, symbol string) (priceMinor int64, currency, asOf string, err error)

	Reset(ctx context.Context) error
}

func IsNotFound(err error) bool {
	return errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows)
}
