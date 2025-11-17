package client

import (
	"context"
)

// Client interface defines the operations for the Pokemon datasource client
type Client interface {
	HealthCheck(ctx context.Context) (*HealthCheckResponse, error)
}

// HealthCheckResponse represents the response from a health check
type HealthCheckResponse struct {
	Status  string
	Message string
}
