package wallet

import (
	"bytes"
	"context"
	"fmt"

	"github.com/CS50X-RGB/payments/internal/platform/apperr"
	"github.com/CS50X-RGB/payments/internal/wallet/walletdb"
	"github.com/google/uuid"
)

// ErrInsufficientFunds is returned then a transfer could take a wallet below
// zero.Clients ger 422 with the code insufficient_funds.
var ErrInsufficientFunds = apperr.NewRule("insufficient_funds", "insufficient funds")

// transfer moves amount from one amunt to another,as one balanced
// transaction,and faislw ith ErrInsufficientFunds if from cant cover it.
func (s *Store) Transfer(ctx context.Context, from, to uuid.UUID, amount int64, currency string) (Transaction, error) {
	var posted Transaction
	err := s.inTx(ctx, func(q *walletdb.Queries) error {
		// Lock both accounts until we commit.another Transfer that touches
		// either one wallets one wait right here,so the balance before stays true.
		first, second := from, to

		if bytes.Compare(from[:], to[:]) > 0 {
			first, second = to, from
		}
		for _, id := range []uuid.UUID{first, second} {
			if _, err := q.LockAccount(ctx, id); err != nil {
				return fmt.Errorf("lock aaccount %s:%w", id, err)
			}
		}

		b, err := q.GetAccountBalance(ctx, from)
		if err != nil {
			return fmt.Errorf("got balance %s:%s", from, err)
		}
		if b.Balance < amount {
			return fmt.Errorf("wallet %s:%v", from, ErrInsufficientFunds)
		}

		posted, err = insertTransaction(ctx, q, NewTransaction{
			Description: "transfer",
			Postings: []Posting{
				{AccountID: from, Direction: Debit, Amount: amount, Cuurency: currency},
				{AccountID: to, Direction: Credit, Amount: amount, Cuurency: currency},
			},
		})
		return err
	})
	if err != nil {
		return Transaction{}, fmt.Errorf("transfer: %w", err)
	}
	return posted, nil
}
