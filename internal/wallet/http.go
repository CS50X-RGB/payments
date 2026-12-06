package wallet

import (
	"net/http"
	"time"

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
	entryResponse struct {
		ID            int64     `json:"id"`
		TransactionID uuid.UUID `json:"transaction_id"`
		Direction     Direction `json:"direction"`
		Amount        Money     `json:"amount"`
		CreatedAt     time.Time `json:"created_at"`
	}
	entryResponses struct {
		entries    []entryResponse `json:"entries"`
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
}
