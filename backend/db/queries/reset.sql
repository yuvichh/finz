-- name: ResetData :exec
TRUNCATE TABLE
  commitment_payments,
  checkin_balances,
  balance_checkins,
  transactions,
  floor_changes,
  commitments,
  savings_goals,
  deposits,
  holdings,
  accounts,
  import_fingerprints,
  quote_cache
RESTART IDENTITY CASCADE;
