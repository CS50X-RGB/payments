package ledger

import (
	"context"
	"crypto/rand"
	"fmt"

	"github.com/CS50X-RGB/payments/internal/database"
	"github.com/CS50X-RGB/payments/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewRepository(queries *db.Queries, pool *pgxpool.Pool) *Repository {
	return &Repository{
		queries: queries,
		pool:    pool,
	}
}

func (r *Repository) GetBalance(
	ctx context.Context,
	accountID pgtype.UUID,
) (int64, error) {
	balance, err := r.queries.GetAccountBalance(ctx, accountID)
	if err != nil {
		return 0, fmt.Errorf("get account balance: %w", err)
	}
	return balance, nil
}

func (r *Repository) CreateAccount(
	ctx context.Context,
	id pgtype.UUID,
	ownerId pgtype.UUID,
	currency string,
) error {
	_, err := r.queries.CreateAccount(ctx, db.CreateAccountParams{
		ID:       id,
		OwnerID:  ownerId,
		Currency: currency,
	})
	if err != nil {
		return fmt.Errorf("create account : %w", err)
	}
	return nil
}

func newUUID() (pgtype.UUID, error) {
	var id pgtype.UUID

	_, err := rand.Read(id.Bytes[:])
	if err != nil {
		return pgtype.UUID{}, err
	}

	id.Bytes[6] = (id.Bytes[6] & 0x0f) | 0x40
	id.Bytes[8] = (id.Bytes[8] & 0x3f) | 0x80
	id.Valid = true

	return id, nil
}

func (r *Repository) CreateTransfer(
	ctx context.Context,
	txID pgtype.UUID,
	reference string,
	description string,
	fromAccountID pgtype.UUID,
	toAccountID pgtype.UUID,
	amount int64,
) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be positive")
	}

	if fromAccountID == toAccountID {
		return fmt.Errorf("source and destination accounts must differ")
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	queries := database.NewQueriesFromTx(tx)

	_, err = queries.CreateLedgerTransaction(ctx, db.CreateLedgerTransactionParams{
		ID:          txID,
		Reference:   reference,
		Description: pgtype.Text{String: description, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("create ledger transaction: %w", err)
	}

	debitID, err := newUUID()
	if err != nil {
		return fmt.Errorf("generate debit entry ID: %w", err)
	}

	creditID, err := newUUID()
	if err != nil {
		return fmt.Errorf("generate credit entry ID: %w", err)
	}

	_, err = queries.CreateLedgerEntry(ctx, db.CreateLedgerEntryParams{
		ID:            debitID,
		TransactionID: txID,
		AccountID:     fromAccountID,
		EntryType:     "DEBIT",
		Amount:        amount,
	})
	if err != nil {
		return fmt.Errorf("create debit entry: %w", err)
	}

	_, err = queries.CreateLedgerEntry(ctx, db.CreateLedgerEntryParams{
		ID:            creditID,
		TransactionID: txID,
		AccountID:     toAccountID,
		EntryType:     "CREDIT",
		Amount:        amount,
	})
	if err != nil {
		return fmt.Errorf("create credit entry: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit ledger transaction: %w", err)
	}

	return nil
}
