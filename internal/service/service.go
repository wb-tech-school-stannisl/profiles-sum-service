package service

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

type SumService struct {
	pool          sync.Pool
	calcCount     atomic.Int64
	activeOps     atomic.Int64
	maxConcurrent int64
}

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

func (s *SumService) Sum(ctx context.Context, a, b int64) (int64, error) {
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	default:
	}

	active := s.activeOps.Add(1)
	defer s.activeOps.Add(-1)

	if active > s.maxConcurrent {
		s.activeOps.Add(-1)
		return 0, ErrOverloaded
	}

	start := time.Now()
	defer func() {
		s.calcCount.Add(1)
	}()

	c := s.pool.Get().(*calcCtx)
	c.start = start
	defer s.pool.Put(c)

	result := addInt64(a, b)

	return result, nil
}

func (s *SumService) SumSimple(a, b int64) int64 {
	s.calcCount.Add(1)
	return addInt64(a, b)
}

func addInt64(a, b int64) int64 {
	return a + b
}

func (s *SumService) GetStats() Stats {
	return Stats{
		TotalCalculations: s.calcCount.Load(),
		ActiveOperations:   s.activeOps.Load(),
	}
}

type Stats struct {
	TotalCalculations int64 `json:"total_calculations"`
	ActiveOperations  int64 `json:"active_operations"`
}

var (
	ErrOverloaded = &ServiceError{Code: 503, Message: "service overloaded"}
)

type ServiceError struct {
	Code    int
	Message string
}

func (e *ServiceError) Error() string {
	return e.Message
}

type BufferedSumService struct {
	*SumService
	bufSize int
}

func (s *BufferedSumService) SumWithBuffer(a, b int64) (int64, time.Duration) {
	start := time.Now()
	result := s.SumSimple(a, b)
	return result, time.Since(start)
}