BEGIN;

-- A wallet belongs to a customer.
-- A system account belongs to us: money enters and leaves
-- the ledger through system accounts.

CREATE TYPE account_kind AS ENUM ('wallet', 'system');

-- Existing accounts without an owner become system accounts.
ALTER TABLE accounts
    ADD COLUMN kind account_kind NOT NULL DEFAULT 'wallet';

UPDATE accounts
SET kind = 'system'
WHERE owner_id IS NULL;

ALTER TABLE accounts
    ALTER COLUMN kind DROP DEFAULT;

-- One wallet per owner and currency.
CREATE UNIQUE INDEX accounts_wallet_owner_currency_idx
    ON accounts (owner_id, currency)
    WHERE kind = 'wallet';

-- One system account per name and currency.
CREATE UNIQUE INDEX accounts_system_name_currency_idx
    ON accounts (name, currency)
    WHERE kind = 'system';

-- Settlement accounts hold funds at our bank.
-- One settlement account per supported currency.

INSERT INTO accounts (kind, name, currency, normal_balance)
VALUES
    ('system', 'settlement', 'EUR', 'debit'),
    ('system', 'settlement', 'GBP', 'debit'),
    ('system', 'settlement', 'JPY', 'debit'),
    ('system', 'settlement', 'USD', 'debit')
ON CONFLICT (name, currency) WHERE kind = 'system'
DO NOTHING;

-- Composite index for reading a wallet's entries in order.
-- Remove the old single-column index if it exists.

DROP INDEX IF EXISTS entries_account_id_idx;

CREATE INDEX entries_account_id_id_idx
    ON entries (account_id, id);

COMMIT;
