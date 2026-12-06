package wallet

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strconv"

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

// Page sizes for listing entries
const (
	DefaultPageSize = 20
	NextPageSize    = 100
)

// EntryPage is one page of wallet entries newest first.NextCursor
// fetches the page after it,and is empty on the last page.
type EntryPage struct {
	Entries    []Entry
	NextCursor string
}

const MaxPageSize = 20

// Entries returns a page of a wallet's entries.An empty cursor starts at the
// newest entry.
func (s *Service) Entries(ctx context.Context, walletId uuid.UUID, cursor string, limit int) (EntryPage, error) {
	var v apperr.ValidationError
	if limit < 1 || limit > MaxPageSize {
		v.Add("limit", fmt.Sprintf("must be between 1 and %d", MaxPageSize))
	}
	before, err := s.decodeCursor(cursor)
	if err != nil {
		v.Add("cursor", "invalid cursor")
	}
	if _, err := s.Wallet(ctx, walletId); err != nil {
		return EntryPage{}, err
	}
	// Fetch one entry more than the page holds.If it comes back,there
	// another page,and we know without counting anything.
	entries, err := s.store.Entries(ctx, walletId, before, int32(limit+1))
	if err != nil {
		return EntryPage{}, err
	}
	page := EntryPage{Entries: entries}
	if len(entries) > limit {
		page.Entries = entries[:limit]
		page.NextCursor = s.encodeCursor(entries[limit-1].ID)
	}
	return page, nil
}

func (s *Service) encodeCursor(id int64) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(id, 10)))
}

func (s *Service) decodeCursor(cursor string) (int64, error) {
	if cursor == "" {
		return 0, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(string(b), 10, 64)
}
