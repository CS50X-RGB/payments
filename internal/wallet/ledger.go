package wallet

import (
	"context"
	"fmt"

	"github.com/CS50X-RGB/payments/internal/platform/postgres"
	"github.com/CS50X-RGB/payments/internal/wallet/walletdb"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Posting is one line of transaction: money in or out of one account
type Posting struct {
	AccountID uuid.UUID
	Direction Direction
	Amount    int64
	Cuurency  string
}

type NewTransaction struct {
	Description string
	Postings    []Posting
}

type Transaction struct {
	walletdb.Transaction
	Enties []Entry `json:"entries"`
}

// WithTx returns a Service thar does all its work inside tx,the callers
// db transaction.See Store.WithTx
func (s *Store) WithTx(tx pgx.Tx) *Service {
	return &Service{store: s.store.WithTx(tx)}
}

// inTx runs fn inside a db transaction,handing it queries bound to that
// transaction.It commits when fn returns nil,and rolls back otherwise.If the
// transaction collides with another one,all of it runs again ,fn included.
// A store from withTx is already inside its caller transaction: fn just joins it.
func (s *Store) inTx(ctx context.Context, fn func(q *walletdb.Queries) error) error {
	if s.tx != nil {
		return fn(s.q)
	}
	return postgres.Retry(ctx, func() error {
		return s.tryTx(ctx, fn)
	})
}

func (s *Store) tryTx(ctx context.Context, fn func(q *walletdb.Queries) error) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return fmt.Errorf("begin : %w", err)
	}
	// Rollback is a no op once the transaction has commited,so deffering it
	// covers every early return,and even a panic,in one line.
	defer tx.Rollback(ctx)

	if err := fn(s.q.WithTx(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// PostTransaction() records the transaction and all of its tranaction and all of its entries atomically.
func (s *Store) PostTransaction(ctx context.Context, nt NewTransaction) (Transaction, error) {
	var posted Transaction
	err := s.inTx(ctx, func(q *walletdb.Queries) error {
		var err error
		posted, err = insertTransaction(ctx, q, nt)
		return err
	})
	if err != nil {
		return Transaction{}, fmt.Errorf("post transaction : %w", err)
	}
	return posted, nil
}

// insertTransaction inserts a tranaction and its entries with q which must
// in bound to a db tranaction: on its own,it isnntt atmoic
func insertTransaction(ctx context.Context, q *walletdb.Queries, nt NewTransaction) (Transaction, error) {
	journal, err := q.CreateTransaction(ctx, nt.Description)
	if err != nil {
		return Transaction{}, fmt.Errorf("insert tranaction: %v", err)
	}
	posted := Transaction{Transaction: journal}
	for _, p := range nt.Postings {
		entry, err := q.CreateEntry(ctx, walletdb.CreateEntryParams{
			TransactionID: journal.ID,
			AccountID:     p.AccountID,
			Direction:     p.Direction,
			Amount:        p.Amount,
			Currency:      p.Cuurency,
		})
		if err != nil {
			return Transaction{}, fmt.Errorf("insert entry: %w", err)
		}
		posted.Enties = append(posted.Enties, entry)
	}
	return posted, nil
}
