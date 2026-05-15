package bench

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"golang.org/x/sync/errgroup"
	"sum-service/internal/handler"
	"sum-service/internal/models"
	"sum-service/internal/service"
)

// BenchmarkSumDirect measures direct service calls
func BenchmarkSumDirect(b *testing.B) {
	svc := service.NewSumService()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = svc.Sum(ctx, 100, 200)
	}
}

// BenchmarkSumSimple measures simple optimized calls
func BenchmarkSumSimple(b *testing.B) {
	svc := service.NewSumService()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = svc.SumSimple(100, 200)
	}
}

// BenchmarkSumHTTP measures full HTTP request/response cycle
func BenchmarkSumHTTP(b *testing.B) {
	svc := service.NewSumService()
	h := handler.NewSumHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/sum", h.Sum)

	server := httptest.NewServer(mux)
	defer server.Close()

	reqBody := models.SumRequest{A: 100, B: 200}
	body, _ := json.Marshal(reqBody)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp, err := http.Post(server.URL+"/api/v1/sum", "application/json", bytes.NewReader(body))
		if err != nil {
			b.Fatal(err)
		}
		io.ReadAll(resp.Body)
		resp.Body.Close()
	}
}

// BenchmarkSumHTTPKeepAlive measures HTTP with keep-alive
func BenchmarkSumHTTPKeepAlive(b *testing.B) {
	svc := service.NewSumService()
	h := handler.NewSumHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/sum", h.Sum)

	server := httptest.NewServer(mux)
	defer server.Close()

	reqBody := models.SumRequest{A: 100, B: 200}
	body, _ := json.Marshal(reqBody)

	client := &http.Client{
		Transport: &http.Transport{
			DisableKeepAlives: false,
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp, err := client.Post(server.URL+"/api/v1/sum", "application/json", bytes.NewReader(body))
		if err != nil {
			b.Fatal(err)
		}
		io.ReadAll(resp.Body)
		resp.Body.Close()
	}
}

// BenchmarkSumBatch measures batch processing with errgroup
func BenchmarkSumBatch(b *testing.B) {
	svc := service.NewSumService()
	h := handler.NewSumHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/sum/batch", h.BatchSum)

	server := httptest.NewServer(mux)
	defer server.Close()

	requests := make([]models.SumRequest, 10)
	for i := 0; i < 10; i++ {
		requests[i] = models.SumRequest{A: int64(i), B: int64(i * 2)}
	}
	body, _ := json.Marshal(requests)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp, err := http.Post(server.URL+"/api/v1/sum/batch", "application/json", bytes.NewReader(body))
		if err != nil {
			b.Fatal(err)
		}
		io.ReadAll(resp.Body)
		resp.Body.Close()
	}
}

// BenchmarkSumConcurrent measures concurrent requests
func BenchmarkSumConcurrent(b *testing.B) {
	svc := service.NewSumService()
	h := handler.NewSumHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/sum", h.Sum)

	server := httptest.NewServer(mux)
	defer server.Close()

	reqBody := models.SumRequest{A: 100, B: 200}
	body, _ := json.Marshal(reqBody)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		client := &http.Client{}
		for pb.Next() {
			resp, err := client.Post(server.URL+"/api/v1/sum", "application/json", bytes.NewReader(body))
			if err != nil {
				b.Fatal(err)
			}
			io.ReadAll(resp.Body)
			resp.Body.Close()
		}
	})
}

// BenchmarkSumContextCancel measures context cancellation overhead
func BenchmarkSumContextCancel(b *testing.B) {
	svc := service.NewSumService()
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = svc.Sum(ctx, 100, 200)
	}
}

// BenchmarkSumWithPool measures sync.Pool effectiveness
func BenchmarkSumWithPool(b *testing.B) {
	pool := &sync.Pool{
		New: func() interface{} {
			return make([]byte, 1024)
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf := pool.Get().([]byte)
		buf = buf[:0]
		pool.Put(buf)
	}
}

// BenchmarkSumNoPool measures without sync.Pool
func BenchmarkSumNoPool(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf := make([]byte, 1024)
		_ = buf
	}
}

// BenchmarkSumJSONEncode measures JSON encoding overhead
func BenchmarkSumJSONEncode(b *testing.B) {
	resp := models.SumResponse{
		Result:  300,
		Latency: "100µs",
		Method:  "standard",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = json.Marshal(resp)
	}
}

// BenchmarkSumJSONDecode measures JSON decoding overhead
func BenchmarkSumJSONDecode(b *testing.B) {
	data := []byte(`{"a":100,"b":200}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var req models.SumRequest
		_ = json.Unmarshal(data, &req)
	}
}

// BenchmarkErrGroup measures errgroup overhead for concurrent operations
func BenchmarkErrGroup(b *testing.B) {
	svc := service.NewSumService()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g, _ := errgroup.WithContext(context.Background())
		for j := 0; j < 10; j++ {
			g.Go(func() error {
				_ = svc.SumSimple(100, 200)
				return nil
			})
		}
		g.Wait()
	}
}

// BenchmarkMemoryAllocation measures memory allocation patterns
func BenchmarkMemoryAllocation(b *testing.B) {
	b.ReportAllocs()

	svc := service.NewSumService()

	for i := 0; i < b.N; i++ {
		_ = svc.SumSimple(100, 200)
	}
}

// CompareBenchmarks runs comparison between implementations
func CompareBenchmarks() {
	fmt.Println("\n=== Benchmark Comparison ===")

	// Run with different sizes
	sizes := []int{100, 1000, 10000}

	for _, size := range sizes {
		fmt.Printf("\nSize: %d requests\n", size)

		// Simple sum
		start := time.Now()
		svc := service.NewSumService()
		for i := 0; i < size; i++ {
			_ = svc.SumSimple(100, 200)
		}
		fmt.Printf("SumSimple: %v\n", time.Since(start))

		// Pooled sum
		start = time.Now()
		for i := 0; i < size; i++ {
			buf := make([]byte, 1024)
			_ = buf
		}
		fmt.Printf("NoPool: %v\n", time.Since(start))
	}
}

var size int

func init() {
	if v := os.Getenv("BENCH_SIZE"); v != "" {
		fmt.Sscanf(v, "%d", &size)
	}
}

// Benchmark results saved for comparison
type BenchmarkResult struct {
	Name      string
	OpsPerSec float64
	AllocedB  int64
	MemOp     float64
}