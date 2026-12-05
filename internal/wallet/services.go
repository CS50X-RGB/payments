package wallet

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/google/uuid"

	"github.com/CS50X-RGB/payments/internal/platform/apperr"
)

// SettlementAccount name the system account that funds deposists: the money
// we hold at our bank,one account per currency.
const SettlementAccount = "settlement"

// MaxAccount caps a single deposist,in moinor units;a millon dollars,or a
// million euros.It catches typos,and keeps sum from overflowing.
const MaxAccount = 100_000_000

// ErrWalletNotFound is returned when there's not wallet with given ID.
var ErrWalletNotFound = fmt.Errorf("wallet : %w", apperr.ErrNotFound)

// Money is an amount in minor units of a currency,like cents for USD.Its
// an integer,never a float,and it never travels without its currency.
type Money struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

// Service is the wallet's busniess logic.It validates input,enforces the rules
// and uses the Store to persist the results.It knows nothing about
// HTTP,so every way into the service gets the same rules.
type Service struct {
	store *Store
}

// NewService returns a Service that keeps its data in store.
func NewService(store *Store) *Service {
	return &Service{store: store}
}

// currencyCode matches the shape of an ISO 4217 code,like USD or EUR.
var currencyCode = regexp.MustCompile(`^[A-Z]{3}`)

// CreateWallet opens a wallet for an owner,in one currency.An owner can
// have one wallet per currency.
func (s *Service) CreateWallet(ctx context.Context, ownerID, currency string) (Account, error) {
	var v apperr.ValidationError
	owner, err := uuid.Parse(ownerID)
	if err != nil || owner == uuid.Nil {
		v.Add("owner_id", "must be a UUID")
	}
	if !currencyCode.MatchString(currency) {
		v.Add("currency", "must be three-letter ISO 4217 code, like USD")
	}

	if err := v.Err(); err != nil {
		return Account{}, err
	}
	// We support a currency when we have settlement account to fund it.
	_, err = s.store.SystemAccount(ctx, SettlementAccount, currency)
	if errors.Is(err, ErrAccountNotFound) {
		v.Add("currency", "unsupported currency")
		return Account{}, err
	}

	acc, err := s.store.CreateAccount(ctx, NewAccount{
		Kind:          KindWallet,
		OwnerID:       &owner,
		Name:          currency + " wallet",
		Currency:      currency,
		NormalBalance: Credit,
	})
	if errors.Is(err, ErrAcountExists) {
		return Account{}, fmt.Errorf("%w : owner already gas a wallet in %s", apperr.ErrConflict, currency)
	}
	return acc, err
}

// Wallet returns the wallet with given ID.
func (s *Service) Wallet(ctx context.Context, id uuid.UUID) (Account, error) {
	acc, err := s.store.Account(ctx, id)
	if errors.Is(err, ErrAccountNotFound) || (err == nil && acc.Kind != KindWallet) {
		// System accounts are ours: to a client,they dont exist
		return Account{}, ErrWalletNotFound
	}

	return acc, err
}

// Balance returns a wallet's balance,derviced from its entries.
func (s *Service) Balance(ctx context.Context, id uuid.UUID) (AccountBalance, error) {
	if _, err := s.Wallet(ctx, id); err != nil {
		return AccountBalance{}, err
	}
	return s.store.Balance(ctx, id)
}

// Deposit adds money from outside to a wallet.It posts a balanced
// transaction: a debit to the settlement account,which now holds the money
// at our bank,and a credit to the wallet,which now ownes it to the customer.
func (s *Service) Deposit(ctx context.Context, walletId uuid.UUID, account Money) (Transaction, error) {
	var v apperr.ValidationError
	switch {
	case account.Amount <= 0:
		v.Add("account", "must be a positive number of minor units,like 1050 for 10.50")
	case account.Amount > MaxAccount:
		v.Add("amount", fmt.Sprintf("must be at most %d", MaxAccount))
	}

	w, err := s.Wallet(ctx, walletId)
	if err != nil {
		return Transaction{}, err
	}

	// The client must say which currency it means,so 500 can never quietly
	// become 500 yen in a dollar wallet.
	if account.Currency != w.Currency {
		v.Add("currency", "must match the wallet's currency, "+w.Currency)
	}
	if err := v.Err(); err != nil {
		return Transaction{}, err
	}
	settlement, err := s.store.SystemAccount(ctx, SettlementAccount, w.Currency)
	if err != nil {
		return Transaction{}, fmt.Errorf("settlement account for %s: %v", w.Currency, err)
	}
	return s.store.PostTransaction(ctx, NewTransaction{
		Description: "deposist",
		Postings: []Posting{
			{AccountID: settlement.ID, Direction: Debit, Amount: account.Amount, Cuurency: w.Currency},
			{AccountID: w.ID, Direction: Credit, Amount: account.Amount, Cuurency: w.Currency},
		},
	})
}
