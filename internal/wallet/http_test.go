package wallet_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CS50X-RGB/payments/internal/wallet"
	"github.com/google/uuid"
)

// call sends one request to api.and returns the recorded response.
func newAPI(t *testing.T) http.Handler {
	t.Helper()
	mux := http.NewServeMux()
	wallet.NewHandler(wallet.NewService(newStore(t))).Register(mux)
	return mux
}

// call sends one request to api,and returns and the recorded response.
func call(api http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	api.ServeHTTP(rr, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rr
}

// decode reads a JSON response into a T,the way a client would.
func decode[T any](t *testing.T, rr *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rr.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %s:%v", rr.Body, err)
	}
	return v
}

// The parts of our responses the tests look at.
type (
	walletJSON struct {
		ID string `json:"id"`
	}
	balanceJSON struct {
		Entries []struct {
			Amount wallet.Money `json:"money"`
		} `json:"entries"`
		NextCursor string `json:"next_cursor"`
	}
	errorJSON struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
)

func walletBody(owner, currency string) string {
	return fmt.Sprintf(`{"owner_id": %q,"currency" : %q}`, owner, currency)
}

// createWallet opens a wallet for a new owner,returns its ID.
func createWallet(t *testing.T, api http.Handler, currency string) string {
	t.Helper()
	rr := call(api, "POST", "/v1/wallets", walletBody(uuid.NewString(), currency))
	if rr.Code != http.StatusCreated {
		t.Fatalf("create wallet: status %d : %s", rr.Code, rr.Body)
	}
	return decode[walletJSON](t, rr).ID
}
