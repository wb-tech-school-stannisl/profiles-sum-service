package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
	"sum-service/internal/models"
	"sum-service/internal/service"
)

// SumHandler handles HTTP requests for sum operations
type SumHandler struct {
	svc      *service.SumService
	respPool sync.Pool
	reqPool  sync.Pool
	bufs     sync.Pool
}

// NewSumHandler creates new handler with connection pooling
func NewSumHandler(svc *service.SumService) *SumHandler {
	h := &SumHandler{svc: svc}

	// Response buffer pool
	h.respPool.New = func() interface{} {
		return &responseBuffer{
			data: make([]byte, 0, 256),
		}
	}

	// Request buffer pool
	h.reqPool.New = func() interface{} {
		return make([]byte, 0, 512)
	}

	// Buffer pool for JSON encoding
	h.bufs.New = func() interface{} {
		return make([]byte, 0, 1024)
	}

	return h
}

type responseBuffer struct {
	data []byte
}

// Sum handles POST /api/v1/sum
func (h *SumHandler) Sum(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	ctx := r.Context()

	// Read body with buffer reuse
	body := h.bufs.Get().([]byte)
	defer h.bufs.Put(body[:0])

	n, err := r.Body.Read(body[:cap(body)])
	if err != nil && err != io.EOF {
		if err != io.ErrUnexpectedEOF {
			writeError(w, http.StatusBadRequest, "failed to read body")
			return
		}
	}
	body = body[:n]

	// Parse request using pooled buffer
	var req models.SumRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	// Process sum with context
	start := time.Now()
	result, err := h.svc.Sum(ctx, req.A, req.B)

	response := models.SumResponse{
		Result:  result,
		Latency: time.Since(start).String(),
		Method:  "standard",
	}

	if err != nil {
		if _, ok := err.(*service.ServiceError); ok {
			writeError(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Encode response with pooled buffer
	respBytes := h.respPool.Get().(*responseBuffer)
	defer h.respPool.Put(respBytes)

	respBytes.data = respBytes.data[:0]
	enc := json.NewEncoder(writerPooler{buf: &respBytes.data})
	enc.Encode(response)

	w.Header().Set("Content-Type", "application/json")
	w.Write(respBytes.data)
}

type writerPooler struct {
	buf *[]byte
}

func (w writerPooler) Write(p []byte) (int, error) {
	*w.buf = append(*w.buf, p...)
	return len(p), nil
}

// Health handles GET /health
func (h *SumHandler) Health(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var wg sync.WaitGroup
	var healthStatus string

	// Parallel health checks using errgroup pattern
	errChan := make(chan error, 2)

	wg.Add(1)
	go func() {
		defer wg.Done()
		select {
		case <-ctx.Done():
			errChan <- ctx.Err()
		case <-time.After(100 * time.Millisecond):
			healthStatus = "healthy"
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = h.svc.GetStats() // Get stats for health check
	}()

	wg.Wait()
	select {
	case err := <-errChan:
		if err != nil {
			healthStatus = "unhealthy"
		}
	default:
	}

	response := models.HealthResponse{
		Status:    healthStatus,
		Timestamp: time.Now(),
		Version:   "1.0.0",
	}

	// Get pooled buffer
	respBytes := h.respPool.Get().(*responseBuffer)
	defer h.respPool.Put(respBytes)

	respBytes.data = respBytes.data[:0]
	enc := json.NewEncoder(writerPooler{buf: &respBytes.data})
	enc.Encode(response)

	w.Header().Set("Content-Type", "application/json")
	w.Write(respBytes.data)
}

// BatchSum handles batch sum operations with errgroup
func (h *SumHandler) BatchSum(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	ctx := r.Context()

	// Read request
	body := h.bufs.Get().([]byte)
	defer h.bufs.Put(body[:0])

	n, err := r.Body.Read(body[:cap(body)])
	if err != nil && err != io.EOF {
		writeError(w, http.StatusBadRequest, "failed to read body")
		return
	}
	body = body[:n]

	var requests []models.SumRequest
	if err := json.Unmarshal(body, &requests); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	if len(requests) > 100 {
		writeError(w, http.StatusBadRequest, "max batch size is 100")
		return
	}

	// Process batch with errgroup for parallel execution
	g, ctx := errgroup.WithContext(ctx)

	results := make([]int64, len(requests))
	errors := make([]error, len(requests))

	for i, req := range requests {
		i := i
		req := req
		g.Go(func() error {
			result, err := h.svc.Sum(ctx, req.A, req.B)
			results[i] = result
			errors[i] = err
			return err
		})
	}

	if err := g.Wait(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := map[string]interface{}{
		"results": results,
		"count":   len(results),
	}

	respBytes := h.respPool.Get().(*responseBuffer)
	defer h.respPool.Put(respBytes)

	respBytes.data = respBytes.data[:0]
	enc := json.NewEncoder(writerPooler{buf: &respBytes.data})
	enc.Encode(response)

	w.Header().Set("Content-Type", "application/json")
	w.Write(respBytes.data)
}

// Metrics handles GET /metrics (simple prometheus-style)
func (h *SumHandler) Metrics(w http.ResponseWriter, r *http.Request) {
	stats := h.svc.GetStats()

	metrics := fmt.Sprintf(`# HELP sum_service_total_calculations Total calculations performed
# TYPE sum_service_total_calculations counter
sum_service_total_calculations %d

# HELP sum_service_active_operations Current active operations
# TYPE sum_service_active_operations gauge
sum_service_active_operations %d
`, stats.TotalCalculations, stats.ActiveOperations)

	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	w.Write([]byte(metrics))
}

func writeError(w http.ResponseWriter, code int, message string) {
	resp := models.ErrorResponse{
		Error:   http.StatusText(code),
		Code:    code,
		Message: message,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(resp)
}

// ValidateRequest validates SumRequest
func ValidateRequest(req *models.SumRequest) error {
	if req.A > 9223372036854775807-req.B {
		return fmt.Errorf("overflow: %d + %d exceeds int64 max", req.A, req.B)
	}
	if req.A < -9223372036854775808+req.B {
		return fmt.Errorf("underflow: %d + %d exceeds int64 min", req.A, req.B)
	}
	return nil
}