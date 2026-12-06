package httpx

import (
	"net/http"
	"strconv"

	"github.com/CS50X-RGB/payments/internal/platform/apperr"
)

// HandleFunc is a HTTP handler that returns its error instea of writing it.
// The error goes to the client throught Error,like every other error.Only return
// one before writing anything to w.
type HandleFunc func(w http.ResponseWriter, r *http.Request) error

func (f HandleFunc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := f(w, r); err != nil {
		Error(w, r, err)
	}
}

// QueryInt returns the query parameter key as int ,or def if it's absent.
// A value that isnt a whole number is a validation error on that parameter.
func QueryInt(r *http.Request, key string, def int) (int, error) {
	s := r.URL.Query().Get(key)
	if s == "" {
		return def, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		var v apperr.ValidationError
		v.Add(key, "must be a whole number")
		return 0, v.Err()
	}
	return n, nil
}
