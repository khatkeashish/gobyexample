package main

import (
	"context"
	"fmt"
	"hit/hit"
	"io"
	"math"
	"net/http"
	"os"
	"os/signal"
	"time"
)

const logo = `
 __  __     __     ______
/\ \_\ \   /\ \   /\__  _\
\ \  __ \  \ \ \  \/_/\ \/
 \ \_\ \_\  \ \_\    \ \_\
  \/_/\/_/   \/_/     \/_/`

const usage = `
Usage:
  -url
       HTTP server URL (required)
  -n
       Number of requests
  -c
       Concurrency level
  -rps
       Requests per second 
`

type env struct {
	stdout io.Writer
	stderr io.Writer
	args   []string
	dryRun bool
}

func main() {
	if err := run(&env{
		os.Stdout,
		os.Stderr,
		os.Args,
		false,
	}); err != nil {
		os.Exit(1)
	}
}

func run(e *env) error {
	c := config{
		n: 100,
		c: 1,
	}

	if err := parseArgs(
		&c,
		e.args[1:],
		e.stderr); err != nil {
		return err
	}

	fmt.Fprintf(
		e.stdout,
		"%s\n\nSending %d requests to %q (concurrency: %d)\n",
		logo, c.n, c.url, c.c,
	)

	if e.dryRun {
		return nil
	}

	if err := runHit(&c, e.stdout); err != nil {
		fmt.Fprintf(
			e.stderr,
			"\nerror occured: %v\n",
			err,
		)
		return err
	}

	return nil
}

func runHit(c *config, stdout io.Writer) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	req, err := http.NewRequest(
		http.MethodGet, c.url, http.NoBody,
	)
	if err != nil {
		return fmt.Errorf("creating a new request: %w", err)
	}
	results, err := hit.SendN(
		ctx,
		c.n,
		req,
		hit.Options{
			Concurrency: c.c,
			RPS:         c.rps,
		},
	)
	if err != nil {
		return fmt.Errorf("sending requests: %w", err)
	}

	printSummary(
		hit.Summarize(results),
		stdout,
	)

	return ctx.Err()
}

func printSummary(sum hit.Summary, stdout io.Writer) {
	fmt.Fprintf(stdout, `
Summary:
    Success:  %.0f%%
    RPS:      %.1f
    Requests: %d
    Errors:   %d
    Bytes:    %d
    Duration: %s
    Fastest:  %s
    Slowest:  %s
`,
		sum.Success,
		math.Round(sum.RPS),
		sum.Requests,
		sum.Errors,
		sum.Bytes,
		sum.Duration.Round(time.Millisecond),
		sum.Fastest.Round(time.Millisecond),
		sum.Slowest.Round(time.Millisecond),
	)
}
