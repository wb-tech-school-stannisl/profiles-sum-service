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

type SumHandler struct {
	svc      *service.SumService
	respPool sync.Pool
	reqPool  sync.Pool
	bufs     sync.Pool
}

func NewSumHandler(svc *service.SumService) *SumHandler {
	h := &SumHandler{svc: svc}

	h.respPool.New = func() interface{} {
		return &responseBuffer{
			data: make([]byte, 0, 256),
		}
	}

	h.reqPool.New = func() interface{} {
		return make([]byte, 0, 512)
	}

	h.bufs.New = func() interface{} {
		return make([]byte, 0, 1024)
	}

	return h
}

type responseBuffer struct {
	data []byte
}

func (h *SumHandler) Sum(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	ctx := r.Context()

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

	var req models.SumRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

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

func (h *SumHandler) Health(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var wg sync.WaitGroup
	var healthStatus string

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
		_ = h.svc.GetStats()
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

	respBytes := h.respPool.Get().(*responseBuffer)
	defer h.respPool.Put(respBytes)

	respBytes.data = respBytes.data[:0]
	enc := json.NewEncoder(writerPooler{buf: &respBytes.data})
	enc.Encode(response)

	w.Header().Set("Content-Type", "application/json")
	w.Write(respBytes.data)
}

func (h *SumHandler) BatchSum(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	ctx := r.Context()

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

func ValidateRequest(req *models.SumRequest) error {
	if req.A > 9223372036854775807-req.B {
		return fmt.Errorf("overflow: %d + %d exceeds int64 max", req.A, req.B)
	}
	if req.A < -9223372036854775808+req.B {
		return fmt.Errorf("underflow: %d + %d exceeds int64 min", req.A, req.B)
	}
	return nil
}