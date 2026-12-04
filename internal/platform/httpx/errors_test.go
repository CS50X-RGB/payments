package httpx_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/CS50X-RGB/payments/internal/platform/apperr"
	"github.com/CS50X-RGB/payments/internal/platform/httpx"
)

// errorResponse mirrors the JSON error body,the way a client would see it.
type errorResponse struct {
	Error struct {
		Code      string            `json:"code"`
		Message   string            `json:"message"`
		RequestID string            `json:"request_id"`
		Fields    map[string]string `json:"fields"`
	} `json:"error"`
}

func decodeError(t *testing.T, rr *httptest.ResponseRecorder) errorResponse {
	t.Helper()

	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var body errorResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body %q: %v", rr.Body, err)
	}

	return body
}

func TestError(t *testing.T) {
	invalid := &apperr.ValidationError{
		Fields: map[string]string{
			"amount": "must be positive",
		},
	}

	tests := []struct {
		name    string
		err     error
		status  int
		code    string
		message string
	}{
		{
			name:    "not found",
			err:     fmt.Errorf("account 42: %w", apperr.ErrNotFound),
			status:  404,
			code:    "not_found",
			message: "account 42: not found",
		},
		{
			name:    "conflict",
			err:     fmt.Errorf("wallet exists: %w", apperr.ErrConflict),
			status:  409,
			code:    "conflict",
			message: "wallet exists: conflict",
		},
		{
			name:    "validation",
			err:     invalid.Err(),
			status:  422,
			code:    "invalid_input",
			message: "invalid input: amount",
		},
		{
			name:    "internal",
			err:     errors.New("dial tcp 10.0.0.7:5432: refused"),
			status:  500,
			code:    "internal",
			message: "internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/", nil)

			httpx.Error(rr, req, tt.err)

			if rr.Code != tt.status {
				t.Errorf("status = %d, want %d", rr.Code, tt.status)
			}

			body := decodeError(t, rr)

			if body.Error.Code != tt.code {
				t.Errorf("code = %q, want %q", body.Error.Code, tt.code)
			}

			if body.Error.Message != tt.message {
				t.Errorf("message = %q, want %q", body.Error.Message, tt.message)
			}
		})
	}
}
