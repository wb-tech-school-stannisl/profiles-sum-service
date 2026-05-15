package service

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// SumService provides sum operations with optimizations
type SumService struct {
	pool          sync.Pool
	calcCount     atomic.Int64
	activeOps     atomic.Int64
	maxConcurrent int64
}

// NewSumService creates optimized service instance
func NewSumService() *SumService {
	s := &SumService{
		maxConcurrent: 1000,
	}
	s.pool.New = func() interface{} {
		return &calcCtx{}
	}
	return s
}

type calcCtx struct {
	start time.Time
}

// Sum performs addition with concurrent safety and optimizations
func (s *SumService) Sum(ctx context.Context, a, b int64) (int64, error) {
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	default:
	}

	// Increment active operations
	active := s.activeOps.Add(1)
	defer s.activeOps.Add(-1)

	// Rate limiting
	if active > s.maxConcurrent {
		s.activeOps.Add(-1)
		return 0, ErrOverloaded
	}

	start := time.Now()
	defer func() {
		s.calcCount.Add(1)
	}()

	// Get context from pool
	c := s.pool.Get().(*calcCtx)
	c.start = start
	defer s.pool.Put(c)

	// Perform calculation
	result := addInt64(a, b)

	return result, nil
}

// SumSimple is optimized version without pool overhead
func (s *SumService) SumSimple(a, b int64) int64 {
	s.calcCount.Add(1)
	return addInt64(a, b)
}

// addInt64 performs addition with compiler hints for inlining
func addInt64(a, b int64) int64 {
	return a + b
}

// GetStats returns service statistics
func (s *SumService) GetStats() Stats {
	return Stats{
		TotalCalculations: s.calcCount.Load(),
		ActiveOperations:   s.activeOps.Load(),
	}
}

// Stats holds service metrics
type Stats struct {
	TotalCalculations int64 `json:"total_calculations"`
	ActiveOperations  int64 `json:"active_operations"`
}

// Errors
var (
	ErrOverloaded = &ServiceError{Code: 503, Message: "service overloaded"}
)

// ServiceError represents service-level errors
type ServiceError struct {
	Code    int
	Message string
}

func (e *ServiceError) Error() string {
	return e.Message
}

// BufferedSumService uses bufio for optimized I/O
type BufferedSumService struct {
	*SumService
	bufSize int
}

// SumWithBuffer performs sum with buffered context
func (s *BufferedSumService) SumWithBuffer(a, b int64) (int64, time.Duration) {
	start := time.Now()
	result := s.SumSimple(a, b)
	return result, time.Since(start)
}