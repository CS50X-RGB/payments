package ledger

import (
	"context"
	"fmt"

	"github.com/CS50X-RGB/payments/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Repository struct {
	queries *db.Queries
}

func NewRepository(queries *db.Queries) *Repository {
	return &Repository{
		queries: queries,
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
