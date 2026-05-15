package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"sum-service/internal/models"
)

func main() {
	url := flag.String("url", "http://localhost:8080/api/v1/sum", "API endpoint")
	requests := flag.Int("n", 10000, "Total number of requests")
	concurrency := flag.Int("c", 100, "Concurrent workers")
	duration := flag.Duration("d", 0, "Test duration (overrides -n)")
	keepAlive := flag.Bool("k", true, "Keep-Alive connections")
	flag.Parse()

	var wg sync.WaitGroup
	var success, errors int64
	var mu sync.Mutex
	var latencies []time.Duration

	client := &http.Client{
		Transport: &http.Transport{
			DisableKeepAlives: !*keepAlive,
		},
	}

	reqBody := models.SumRequest{A: 100, B: 200}
	_, _ = json.Marshal(reqBody) // Pre-serialize for reference

	start := time.Now()
	endTime := start.Add(*duration)

	sem := make(chan struct{}, *concurrency)

	for i := 0; i < *requests; i++ {
		if *duration > 0 && time.Now().After(endTime) {
			break
		}

		sem <- struct{}{}
		wg.Add(1)

		go func() {
			defer wg.Done()
			defer func() { <-sem }()

			reqStart := time.Now()

			resp, err := client.Post(*url, "application/json", nil)
			if err != nil {
				atomic.AddInt64(&errors, 1)
				return
			}

			// Reuse body buffer
			_, err = io.ReadAll(resp.Body)
			resp.Body.Close()

			latency := time.Since(reqStart)

			if resp.StatusCode != http.StatusOK {
				atomic.AddInt64(&errors, 1)
				return
			}

			atomic.AddInt64(&success, 1)

			mu.Lock()
			if len(latencies) < 10000 {
				latencies = append(latencies, latency)
			}
			mu.Unlock()
		}()
	}

	wg.Wait()
	elapsed := time.Since(start)

	// Calculate statistics
	var min, max, avg time.Duration
	if len(latencies) > 0 {
		min = latencies[0]
		max = latencies[0]
		var sum int64
		for _, l := range latencies {
			if l < min {
				min = l
			}
			if l > max {
				max = l
			}
			sum += int64(l)
		}
		avg = time.Duration(sum / int64(len(latencies)))
	}

	// Calculate percentiles
	var p50, p95, p99 time.Duration
	if len(latencies) > 0 {
		// Sort latencies (simple sort for small arrays)
		for i := 0; i < len(latencies)-1; i++ {
			for j := i + 1; j < len(latencies); j++ {
				if latencies[j] < latencies[i] {
					latencies[i], latencies[j] = latencies[j], latencies[i]
				}
			}
		}

		p50 = latencies[len(latencies)*50/100]
		p95 = latencies[len(latencies)*95/100]
		if len(latencies) > 1 {
			p99 = latencies[len(latencies)*99/100]
		}
	}

	fmt.Println("\n=== Load Test Results ===")
	fmt.Printf("Requests:      %d\n", *requests)
	fmt.Printf("Concurrency:   %d\n", *concurrency)
	fmt.Printf("Success:       %d\n", success)
	fmt.Printf("Errors:        %d\n", errors)
	fmt.Printf("Duration:      %v\n", elapsed)
	fmt.Printf("RPS:           %.2f\n", float64(success)/elapsed.Seconds())
	fmt.Printf("\nLatencies:\n")
	fmt.Printf("  Min:    %v\n", min)
	fmt.Printf("  Avg:    %v\n", avg)
	fmt.Printf("  Max:    %v\n", max)
	fmt.Printf("  p50:    %v\n", p50)
	fmt.Printf("  p95:    %v\n", p95)
	fmt.Printf("  p99:    %v\n", p99)
}

// HTTPClient implements load testing with connection pooling
type HTTPClient struct {
	client   *http.Client
	baseURL  string
	poolSize int
}

func NewHTTPClient(baseURL string, poolSize int) *HTTPClient {
	return &HTTPClient{
		baseURL: baseURL,
		client: &http.Client{
			Transport: &http.Transport{
				MaxIdleConns:        poolSize,
				MaxIdleConnsPerHost: poolSize,
			},
		},
		poolSize: poolSize,
	}
}

func (c *HTTPClient) DoSum(ctx context.Context, a, b int64) (*models.SumResponse, error) {
	req := models.SumRequest{A: a, B: b}
	_, _ = json.Marshal(req) // Serialize for reference

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL, nil)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result models.SumResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// save results to file
func saveResults(results []Result, filename string) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(results)
}

type Result struct {
	Timestamp time.Time
	Success   bool
	Latency   time.Duration
}