package hit

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

type testEnv struct {
	stdout strings.Builder
	stderr strings.Builder
}

// roundTripperFunc is an adapter to allow the use of ordinary
// functions as an [http.roundTripper]. If the receiver f is a
// function with appropriate siganture, roundTripperFunc(f)
// is an [http.roundTripper] that calls the receiver
type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func testRun(args ...string) (*testEnv, error) {
	var tenv testEnv
	err := run(&env{
		args:   append([]string{"hit"}, args...),
		stdout: &tenv.stdout,
		stderr: &tenv.stderr,
		dryRun: true,
	})
	return &tenv, err
}

func TestRunValidInput(t *testing.T) {
	t.Parallel()

	tenv, err := testRun("https://github.com/inancgumus")
	if err != nil {
		t.Fatalf("got %q;\nwant nil err", err)
	}
	if n := tenv.stdout.Len(); n == 0 {
		t.Errorf("stdout = 0 bytes; want >0")
	}
	if n := tenv.stderr.Len(); n != 0 {
		t.Errorf(
			"stderr = %d bytes; want 0; stderr:\n%s",
			n, tenv.stderr.String(),
		)
	}
}

func TestRunInvalidInput(t *testing.T) {
	t.Parallel()

	tenv, err := testRun(
		"-c=2", "-n=1", "invalid-url",
	)
	if err == nil {
		t.Fatalf("got nil; want err")
	}
	if n := tenv.stderr.Len(); n == 0 {
		t.Error("stderr = 0 bytes; want >0")
	}
}

func TestSendStatusCode(t *testing.T) {
	t.Parallel()

	req, err := http.NewRequest(http.MethodGet, "/", http.NoBody)
	if err != nil {
		t.Fatalf("creating http request: %v", err)
	}

	fake := func(_ *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusInternalServerError,
		}, nil
	}
	client := &http.Client{
		Transport: roundTripperFunc(fake),
	}

	result := Send(client, req)

	if result.Status != http.StatusInternalServerError {
		t.Errorf("got %d, want %d", result.Status, http.StatusInternalServerError)
	}
}

func TestSendN(t *testing.T) {
	t.Parallel()

	var hits atomic.Int64

	srv := httptest.NewServer(http.HandleFunc(
		func(_ http.ResponseWriter, _ *http.Request) {
			hits.Add(1)
		},
	))

	defer src.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL, http.NoBody)
	if err != nil {
		t.Fatalf("creating http request: %v", err)
	}

	results, err := SendN(t.Context(), 10, req, Options{
		Concurrency: 5,
	})
	if err != nil {
		t.Fatalf("SendN() err=%v, want nil", err)
	}

	for range results { // just consume the results
	}

	if got := hits.Load(); got != 10 {
		t.Errorf("got %d hits, want 10", got)
	}
}
