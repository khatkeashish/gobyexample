package hit

import (
	"context"
	"fmt"
	"io"
	"iter"
	"net/http"
	"time"
)

// Result is performance metrics of a single [http.Request]
type Result struct {
	Status   int           // Status is HTTP status code
	Bytes    int64         // Bytes is the number of Bytes transferred
	Duration time.Duration // Duration is the time to complete the Request
	Error    error         // Error received after seting a Request
}

// Results is an iterator for [Result] values
// Anonymous function which takes yield func as input
// which takes [Result] as input and yield function returns [bool]
type Results iter.Seq[Result] // func(yield func(Result) bool)

// Send sends an HTTP request and returns a performance [Result]
func Send(client *http.Client, req *http.Request) Result {
	started := time.Now()
	var (
		bytes int64
		code  int
	)
	resp, err := client.Do(req)
	if err == nil { // no error
		defer resp.Body.Close()
		code = resp.StatusCode
		bytes, err = io.Copy(
			io.Discard,
			resp.Body,
		)
	}
	return Result{
		Status:   code,
		Bytes:    bytes,
		Duration: time.Since(started),
		Error:    err,
	}
}

// SendN sends N requests using [Send]
// It returns a single-use [Results] iterator that
// pushes [Result] for each [http.Request] sent.
func SendN(ctx context.Context, n int, req *http.Request, opts Options) (Results, error) {
	opts = withDefaults(opts)
	if n <= 0 {
		return nil, fmt.Errorf("n must be positive: got %d", n)
	}
	// Other checks

	ctx, cancel := context.WithCancel(ctx)

	results := runPipeline(ctx, n, req, opts)
	return func(yield func(Result) bool) {
		defer cancel()
		for result := range results {
			if !yield(result) {
				return
			}
		}
	}, nil
}

type Summary struct {
	Requests int           // Requests is total number of requests made
	Errors   int           // Errors is total number of failed Requests
	Bytes    int64         // Bytes is total number of bytes transferred
	RPS      float64       // RPS limits the number of requests per second
	Duration time.Duration // Duration is the total time taken by requests
	Fastest  time.Duration // Fastest is the fastest request duration
	Slowest  time.Duration // Slowest is the slowest request duration
	Success  float64       // Success is the ratio of successful requests
}

// Summarize returns a [Summary] of [Results].
func Summarize(results Results) Summary {
	var s Summary

	if results == nil {
		return s
	}

	started := time.Now()
	for r := range results {
		s.Requests++
		s.Bytes += r.Bytes

		if r.Error != nil || r.Status != http.StatusOK {
			s.Errors++
		}

		if s.Fastest == 0 {
			s.Fastest = r.Duration
		}

		if r.Duration < s.Fastest {
			s.Fastest = r.Duration
		}

		if r.Duration > s.Slowest {
			s.Slowest = r.Duration
		}
	}
	if s.Requests > 0 {
		s.Success = (float64(s.Requests-s.Errors) /
			float64(s.Requests)) * 100
	}
	s.Duration = time.Since(started)
	s.RPS = float64(s.Requests) / s.Duration.Seconds()

	return s
}
