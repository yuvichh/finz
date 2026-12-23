package store

import (
	"time"

	"finz/internal/clock"
	"finz/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func newID() string { return uuid.NewString() }

func now() time.Time { return clock.Now() }

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(clock.Location()).Format(time.RFC3339Nano)
}

func formatDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format("2006-01-02")
}

func parseDate(s string) (time.Time, error) {
	return clock.ParseDate(s)
}

func parseTime(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, nil
	}
	return time.Parse(time.RFC3339, s)
}

func int32Ptr(v *int) *int32 {
	if v == nil {
		return nil
	}
	n := int32(*v)
	return &n
}

func intPtr(v *int32) *int {
	if v == nil {
		return nil
	}
	n := int(*v)
	return &n
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func strVal(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func optionalText(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func dateOrNil(s string) pgtype.Date {
	if s == "" {
		return pgtype.Date{}
	}
	t, err := clock.ParseDate(s)
	if err != nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: t, Valid: true}
}

func formatPgDate(d pgtype.Date) string {
	if !d.Valid {
		return ""
	}
	return formatDate(d.Time)
}

func timestamptzOrNil(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

func accountFromRow(
	id, name, typ, institution, currency string,
	balance int64,
	include bool,
	statementDay, dueDay *int32,
	notes string,
	createdAt, updatedAt time.Time,
) models.Account {
	return models.Account{
		ID:                   id,
		Name:                 name,
		Type:                 models.AccountType(typ),
		Institution:          institution,
		Currency:             currency,
		BalanceMinor:         balance,
		IncludeInSafeToSpend: include,
		StatementDay:         intPtr(statementDay),
		DueDay:               intPtr(dueDay),
		Notes:                notes,
		CreatedAt:            formatTime(createdAt),
		UpdatedAt:            formatTime(updatedAt),
	}
}
