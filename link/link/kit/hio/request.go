package hio

import (
	"io"
	"net/http"
)

// MaxBytesReader is like [http.MaxBytesReader].
func MaxBytesReader(w http.ResponseWriter, rc io.ReadCloser, max int64) io.ReadCloser {
	type unwrapper interface {
		Unwrap() http.ResponseWriter
	}
	for {
		v, ok := w.(unwrapper)
		if !ok {
			break
		}

		w = v.Unwrap()
	}
	return http.MaxBytesReader(w, rc, max)
}
