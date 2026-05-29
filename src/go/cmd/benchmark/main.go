package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

type result struct {
	Language          string  `json:"language"`
	Requests          int     `json:"requests"`
	Concurrency       int     `json:"concurrency"`
	ElapsedMS         float64 `json:"elapsed_ms"`
	RequestsPerSecond float64 `json:"requests_per_second"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	requests := flag.Int("requests", 200, "number of HTTP requests")
	concurrency := flag.Int("concurrency", 20, "number of concurrent workers")
	delay := flag.Duration("delay", 10*time.Millisecond, "local test server delay")
	targetURL := flag.String("url", "", "optional URL for real HTTP benchmark")
	flag.Parse()
	if *requests <= 0 || *concurrency <= 0 {
		return fmt.Errorf("requests and concurrency must be positive")
	}

	started := time.Now()
	var err error
	if *targetURL == "" {
		err = runSimulatedCollection(context.Background(), *requests, *concurrency, *delay)
	} else {
		err = runRequests(context.Background(), *targetURL, *requests, *concurrency)
	}
	if err != nil {
		return err
	}
	elapsed := time.Since(started)
	return json.NewEncoder(os.Stdout).Encode(result{
		Language:          "go",
		Requests:          *requests,
		Concurrency:       *concurrency,
		ElapsedMS:         float64(elapsed.Microseconds()) / 1000,
		RequestsPerSecond: float64(*requests) / elapsed.Seconds(),
	})
}

func runSimulatedCollection(ctx context.Context, requests int, concurrency int, delay time.Duration) error {
	jobs := make(chan struct{}, requests)
	var wg sync.WaitGroup
	for worker := 0; worker < concurrency; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				select {
				case <-ctx.Done():
					return
				case <-time.After(delay):
				}
			}
		}()
	}
	for index := 0; index < requests; index++ {
		jobs <- struct{}{}
	}
	close(jobs)
	wg.Wait()
	return ctx.Err()
}

func runRequests(ctx context.Context, url string, requests int, concurrency int) error {
	client := &http.Client{Timeout: 5 * time.Second}
	jobs := make(chan struct{}, requests)
	errs := make(chan error, requests)
	var wg sync.WaitGroup

	for worker := 0; worker < concurrency; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
				if err != nil {
					errs <- err
					continue
				}
				resp, err := client.Do(req)
				if err != nil {
					errs <- err
					continue
				}
				_ = resp.Body.Close()
				if resp.StatusCode != http.StatusOK {
					errs <- fmt.Errorf("unexpected status %d", resp.StatusCode)
				}
			}
		}()
	}
	for index := 0; index < requests; index++ {
		jobs <- struct{}{}
	}
	close(jobs)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}
