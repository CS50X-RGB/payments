package httpx

import (
	"context"
	"crypto/rand"
	"log/slog"
	"net/http"

	"github.com/CS50X-RGB/payments/internal/platform/logging"
)

// RequestIDHeader carries a request ;s ID between services,and back to clients.
const RequestIDHeader = "X-Request-ID"

type requestIDKey struct{}

// RequesrID gives every request an  ID.it keeps a valid ID sent by the caller,
// so one ID can follow a request across services,and amkes a new one
// otherwise.The ID goes into the context,onton every log line,and back to the xlient int the repinse
func RequestID(next http.Handler) http.Handler {
	return http.HandleFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(RequestIDHeader)
		if !validRequestID(id) {
			id = rand.Text()
		}
		ctx := context.WithValue(r.Context(), requestIDKey{}, id)
		ctx = logging.With(ctx, slog.String("request_id", id))
		w.Handler().Set(RequestIDHeader, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
