package wallet

import (
	"net/http"
	"time"

	"github.com/CS50X-RGB/payments/internal/platform/httpx"
	"github.com/google/uuid"
)

// The API's JSON shapes.They are separate from the database models on
// purpose: those follow the schmea,these are a contract with our clients.
type (
	walletResponse struct {
		ID        uuid.UUID  `json:"id"`
		OwnerID   *uuid.UUID `json:"owner_id"`
		Currency  string     `json:"currency"`
		CreatedAt time.Time  `json:"created_at"`
	}
	balanceResponse struct {
		WalletId uuid.UUID `json:"wallet_id"`
		Balance  Money     `json:"balance"`
	}
	depositResponse struct {
		TransactionID uuid.UUID `json:"transaction_id"`
		WalletID      uuid.UUID `json:"wallet_id"`
		Amount        Money     `json:"amount"`
		CreatedAt     time.Time `json:"created_at"`
	}
	transferResponse struct {
		TransactionID uuid.UUID `json:"transaction_id"`
		From          uuid.UUID `json:"from"`
		To            uuid.UUID `json:"to"`
		Amount        Money     `json:"amount"`
		CreatedAt     time.Time `json:"created_at"`
	}
	entryResponse struct {
		ID            int64     `json:"id"`
		TransactionID uuid.UUID `json:"transaction_id"`
		Direction     Direction `json:"direction"`
		Amount        Money     `json:"amount"`
		CreatedAt     time.Time `json:"created_at"`
	}
	entryResponses struct {
		Entries    []entryResponse `json:"entries"`
		NextCursor string          `json:"next_cursor,omitempty"`
	}
)

func toWallet(a Account) walletResponse {
	return walletResponse{ID: a.ID, OwnerID: a.OwnerID, Currency: a.Currency, CreatedAt: a.CreatedAt}
}

// HandlerFunc serves the wallet API over HTTP.It only translates: JSON and URLs
// in,calls to the Service,JSON out.The rules live in the Service.
type Handler struct {
	svc *Service
}

// NewHandler returns a Handler that servers svc
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Register adds the wallet APIs routes to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("POST /v1/wallets", httpx.HandleFunc(h.createWallet))
	mux.Handle("GET /v1/wallets/{id}", httpx.HandleFunc(h.getWallet))
	mux.Handle("GET /v1/wallets/{id}/balance", httpx.HandleFunc(h.getBalance))
	mux.Handle("POST /v1/wallets/{id}/deposits", httpx.HandleFunc(h.deposit))
	mux.Handle("GET /v1/wallets/{id}/entries", httpx.HandleFunc(h.listEntries))
	mux.Handle("POST /v1/transfers", httpx.HandleFunc(h.transfer))
}

// walletId reads the wallet ID from the URL.An Id that isnt a UUID cant
// name wallet so its 404 just like a unknown one.
func walletID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return uuid.Nil, ErrAccountNotFound
	}
	return id, nil
}

func (h *Handler) createWallet(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		OwnerId  string `json:"owner_id"`
		Currency string `json:"currency"`
	}

	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		return err
	}

	acc, err := h.svc.CreateWallet(r.Context(), req.OwnerId, req.Currency)
	if err != nil {
		return err
	}
	w.Header().Set("Location", "/v1/wallets/"+acc.ID.String())
	httpx.WriteJSON(w, r, http.StatusCreated, toWallet(acc))
	return nil
}

func (h *Handler) getWallet(w http.ResponseWriter, r *http.Request) error {
	id, err := walletID(r)
	if err != nil {
		return err
	}
	acc, err := h.svc.Wallet(r.Context(), id)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, r, http.StatusOK, toWallet(acc))
	return nil
}

func (h *Handler) getBalance(w http.ResponseWriter, r *http.Request) error {
	id, err := walletID(r)
	if err != nil {
		return err
	}
	b, err := h.svc.Balance(r.Context(), id)
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, r, http.StatusOK, balanceResponse{
		WalletId: b.AccountID,
		Balance:  Money{Amount: b.Balance, Currency: b.Currency},
	})
	return nil
}

func (h *Handler) deposit(w http.ResponseWriter, r *http.Request) error {
	id, err := walletID(r)
	if err != nil {
		return err
	}
	var amount Money
	if err = httpx.DecodeJSON(w, r, &amount); err != nil {
		return err
	}
	tx, err := h.svc.Deposit(r.Context(), id, amount)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, r, http.StatusCreated, depositResponse{
		TransactionID: tx.ID,
		WalletID:      id,
		Amount:        amount,
		CreatedAt:     tx.CreatedAt,
	})
	return nil
}

func (h *Handler) listEntries(w http.ResponseWriter, r *http.Request) error {
	id, err := walletID(r)
	if err != nil {
		return err
	}
	limit, err := httpx.QueryInt(r, "limit", DefaultPageSize)
	if err != nil {
		return err
	}
	page, err := h.svc.Entries(r.Context(), id, r.URL.Query().Get("cursor"), limit)
	if err != nil {
		return err
	}
	resp := entryResponses{
		Entries:    make([]entryResponse, len(page.Entries)),
		NextCursor: page.NextCursor,
	}
	for i, e := range page.Entries {
		resp.Entries[i] = entryResponse{
			ID:            e.ID,
			TransactionID: e.TransactionID,
			Direction:     e.Direction,
			Amount:        Money{Amount: e.Amount, Currency: e.Currency},
			CreatedAt:     e.CreatedAt,
		}
	}
	// For this demo only: a slow n/w,after the money already moved.
	time.Sleep(2 * time.Second)
	httpx.WriteJSON(w, r, http.StatusOK, resp)
	return nil
}

func (h *Handler) transfer(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		From     string `json:"from"`
		To       string `json:"to"`
		Amount   int64  `json:"amount"`
		Currency string `json:"currency"`
	}

	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		return err
	}

	amount := Money{Amount: req.Amount, Currency: req.Currency}
	tr, err := h.svc.Transfer(r.Context(), req.From, req.To, amount)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, r, http.StatusCreated, transferResponse{
		TransactionID: tr.TransactionID,
		From:          tr.From,
		To:            tr.To,
		Amount:        tr.Amount,
		CreatedAt:     tr.CreatedAt,
	})
	return nil
}
