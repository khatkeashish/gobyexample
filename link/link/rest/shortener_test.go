package rest

import (
	"io"
	"net/http"
	"testing"
)

// newRequest creates a new [http.Request] for testing.
// It fails the calling test if it cannot create the new request.
func newRequest(
	tb testing.TB,
	method string,
	target string,
	body io.Reader,
) *http.Request {
	tb.Helper()

	r, err := http.NewRequest(method, target, body)
	if err != nil {
		tb.Fatalf(
			"newRequest() err = %v, want nil",
			err,
		)
	}

	return r
}
