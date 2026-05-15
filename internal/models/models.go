package models

import "time"

// SumRequest represents incoming JSON request for sum operation
type SumRequest struct {
	A int64 `json:"a"`
	B int64 `json:"b"`
}

// SumResponse represents response with result and metadata
type SumResponse struct {
	Result  int64     `json:"result"`
	Latency string    `json:"latency"`
	Method  string    `json:"method"`
}

// ErrorResponse represents API error
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Message string `json:"message,omitempty"`
}

// HealthResponse represents health check response
type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
}

// ValidationError is returned when request validation fails
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}