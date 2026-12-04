BEGIN;

-- A wallet belongs to customer.A system account belongs to us: money
-- enters and leaver the ledger throguh system accounts.
CREATE TYPE account_kind AS ENUM ('wallet','system');

-- Existing accounts without an owner become system accounts.
ALTER TABLE accounts ADD COLUMN kind account_kind NOT NULL DEFAULT 'wallet';
UPDATE accounts SET kind = 'system' WHERE owner_id is NULL;
ALTER TABLE accounts ALTER COLUMN kind DROP DEFAULT;

