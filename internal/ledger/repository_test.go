package ledger

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/CS50X-RGB/payments/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestGetBalance_EmptyAccount(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping database: %v", err)
	}

	queries := db.New(pool)
	repo := NewRepository(queries, pool)

	accountID := pgtype.UUID{
		Bytes: [16]byte{1},
		Valid: true,
	}

	ownerID := pgtype.UUID{
		Bytes: [16]byte{2},
		Valid: true,
	}

	err = repo.CreateAccount(ctx, accountID, ownerID, "INR")
	if err != nil {
		t.Fatalf("create account: %v", err)
	}

	balance, err := repo.GetBalance(ctx, accountID)
	if err != nil {
		t.Fatalf("get balance: %v", err)
	}

	if balance != 0 {
		t.Fatalf("expected balance 0, got %d", balance)
	}
}

func TestCreateTransfer_DoubleEntry(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db.New(pool), pool)

	fromID, err := newUUID()
	if err != nil {
		t.Fatal(err)
	}

	toId, err := newUUID()
	if err != nil {
		t.Fatal(err)
	}

	ownerId, err := newUUID()
	if err != nil {
		t.Fatal(err)
	}

	txId, err := newUUID()
	if err != nil {
		t.Fatal(err)
	}

	err = repo.CreateAccount(ctx, fromID, ownerId, "INR")
	if err != nil {
		t.Fatal(err)
	}

	err = repo.CreateAccount(ctx, toId, ownerId, "INR")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(ctx,
			`DELETE FROM ledger_entries WHERE account_id = $1 OR account_id = $2`, fromID, toId,
		)

		_, _ = pool.Exec(ctx,
			`DELETE FROM ledger_transactions WHERE id = $1`, txId,
		)

		_, _ = pool.Exec(ctx,
			`DELETE FROM accounts WHERE id = $1 OR id = $2`, fromID, toId,
		)
	})
}
