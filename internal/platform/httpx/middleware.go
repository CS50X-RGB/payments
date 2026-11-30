// Package httpx is HTTP plumbing everu service shares: middleware,`json:"
// helpers and one consistent way to turn errors into response.
package httpx

import (
	"log/slog"
	"net/http"
	"slices"
	"time"
)

type Middleware func(http.Handler) http.Handler

// Chain wraps h in mw.The first middleware is the outermost;it sees the request. first,
// and response last.
func Chain(h http.Handler, mw ...Middleware) http.Handler {
	for _, m := range slices.Backward(mw) {
		h = m(h)
	}
	return h
}

// statusRecorder is ResponseWriter that remembers the status code and counts
// the bytes writtem,which standard ResponseWriter doesn't expose.
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *statusRecorder) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusRecorder) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += n
	return n, err
}

// Unwrap lets http.ResponseController reach the real ResponseWriter,for
// features like Flush that our wrapper doesn't implemnt itself.
func (w *statusRecorder) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// AccessLog logs one line per request when it completes : the method,path,
// status ,duration and response size.Server erros are logged as errors
func AccessLog(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w}
			next.ServeHTTP(rec, r)

			if rec.status == 0 {
				rec.status = http.StatusOK
			}
			level := slog.LevelInfo
			if rec.status >= 500 {
				level = slog.LevelError
			}
			logger.LogAttrs(r.Context(), level, "request",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", rec.status),
				slog.Duration("duration", time.Since(start)),
				slog.Int("bytes", rec.bytes),
			)
		})
	}
}

// Errors
// ErrCode             Code Code_Short_Form
// appaerr.ErrNotFound 404 not_found
// appaerr.ErrConflict 409 conflict
// *appaerr.ValidationError 422 invalid_input
// malformed JSON body 400 bad_request
// body over 1MiB       413 body_too_large
// anything else 				500 internal
