package models

import "time"

type SumRequest struct {
	A int64 `json:"a"`
	B int64 `json:"b"`
}

type SumResponse struct {
	Result  int64  `json:"result"`
	Latency string `json:"latency"`
	Method  string `json:"method"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Message string `json:"message,omitempty"`
}

type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}