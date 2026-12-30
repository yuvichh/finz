-- +goose Up
-- Check-in corrections are adjustments, never earned income or ordinary spending.
UPDATE transactions
SET type = 'adjustment'
WHERE type IN ('income', 'expense')
  AND (
    category = 'Miscellaneous / Unaccounted'
    OR note ILIKE 'Bank check-in%'
  );

-- Split historical deposit closes: returned principal is a transfer; only interest is income.
-- +goose StatementBegin
DO $$
DECLARE
  rec RECORD;
  principal BIGINT;
  interest BIGINT;
  months INT;
BEGIN
  FOR rec IN
    SELECT
      t.id,
      t.account_id,
      t.amount_minor,
      t.occurred_on,
      t.note,
      t.created_at,
      t.updated_at,
      d.id AS deposit_id,
      d.type AS deposit_type,
      d.principal_minor,
      d.monthly_installment_minor,
      d.start_date,
      d.maturity_date,
      d.institution
    FROM transactions t
    JOIN deposits d ON t.client_id = 'deposit-close-' || d.id
  LOOP
    principal := COALESCE(rec.principal_minor, 0);
    IF rec.deposit_type = 'rd' AND principal = 0 THEN
      months := (
        EXTRACT(YEAR FROM age(rec.maturity_date, rec.start_date)) * 12
        + EXTRACT(MONTH FROM age(rec.maturity_date, rec.start_date))
      )::INT;
      IF months < 0 THEN
        months := 0;
      END IF;
      principal := COALESCE(rec.monthly_installment_minor, 0) * months;
    END IF;
    IF principal < 0 THEN
      principal := 0;
    END IF;
    IF principal > rec.amount_minor THEN
      principal := rec.amount_minor;
    END IF;
    interest := rec.amount_minor - principal;

    UPDATE transactions
    SET type = 'transfer',
        category = 'Deposit principal',
        amount_minor = CASE WHEN principal > 0 THEN principal ELSE rec.amount_minor END
    WHERE id = rec.id;

    IF principal > 0 AND interest > 0 THEN
      INSERT INTO transactions (
        id, account_id, amount_minor, type, category, note, occurred_on, created_at, updated_at, client_id
      ) VALUES (
        gen_random_uuid()::text,
        rec.account_id,
        interest,
        'income',
        'Deposit interest',
        rec.institution || ' interest',
        rec.occurred_on,
        rec.created_at,
        rec.updated_at,
        'deposit-interest-' || rec.deposit_id
      )
      ON CONFLICT (client_id) WHERE client_id IS NOT NULL AND client_id <> '' DO NOTHING;
    END IF;
  END LOOP;
END $$;
-- +goose StatementEnd

-- Any remaining deposit-close rows that could not be matched stay out of income.
UPDATE transactions
SET type = 'transfer',
    category = 'Deposit principal'
WHERE category = 'Deposit close'
  AND type <> 'transfer';

-- +goose Down
-- Cash-flow reclassification is not reversed: principal and interest rows stay split.
SELECT 1;
