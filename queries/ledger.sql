-- name: GetAccountBalance :one
SELECT COALESCE(
    SUM(
        CASE 
            WHEN entry_type = 'CREDIT' THEN amount 
            WHEN entry_type = 'DEBIT' THEN -amount
        END
    ),
  0)::BIGINT as balance
FROM ledger_entries
WHERE account_id = $1;

-- name: CreateAccount :one 
INSERT INTO accounts (
    id,owner_id,currency
) VALUES ($1,$2,$3) RETURNING *;


-- name: CreateLedgerTransaction :one 
INSERT INTO ledger_transactions (
    id,
    reference,
    description
)
VALUES ($1, $2, $3)
RETURNING *;


-- name: CreateLedgerEntry :one 
INSERT INTO ledger_entries (
   id,
   transaction_id,
   account_id,
   entry_type,
   amount 
) VALUES ($1,$2,$3,$4,$5)
RETURNING *;


-- name: LockAccount :one 
SELECT id 
FROM accounts
WHERE id = $1 
FOR UPDATE;
