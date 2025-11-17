package rest

import (
	"context"
	"fmt"

	"github.com/itsmylife/pokemon-datasource/pkg/client"
)

// Client is a REST API client that implements the client.Client interface
type Client struct {
	endpoint string
	apiKey   string
}

// NewClient creates a new REST API client
func NewClient(endpoint, apiKey string) client.Client {
	return &Client{
		endpoint: endpoint,
		apiKey:   apiKey,
	}
}

// HealthCheck performs a health check using REST API
func (c *Client) HealthCheck(ctx context.Context) (*client.HealthCheckResponse, error) {
	return &client.HealthCheckResponse{
		Status:  "error",
		Message: "REST API client is not yet implemented. But that should'nt prevent you implementing it yourself.",
	}, fmt.Errorf("rest api client not implemented")
}
