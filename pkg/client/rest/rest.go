package rest

import (
	"context"
	"fmt"

	"github.com/itsmylife/pokemon-datasource/pkg/client"
)

// RestAPIClient is a REST API client that implements the client.Client interface
type RestAPIClient struct {
	endpoint string
	apiKey   string
}

// NewClient creates a new REST API client
func NewClient(endpoint, apiKey string) client.Client {
	return &RestAPIClient{
		endpoint: endpoint,
		apiKey:   apiKey,
	}
}

// HealthCheck performs a health check using REST API
func (c *RestAPIClient) HealthCheck(ctx context.Context) (*client.HealthCheckResponse, error) {
	return &client.HealthCheckResponse{
		Status:  "error",
		Message: "REST API client is not yet implemented. But that shouldn't prevent you implementing it yourself.",
	}, fmt.Errorf("rest api client not implemented")
}

// Query executes a Pokemon query with filters using REST API
func (c *RestAPIClient) Query(ctx context.Context, query *client.QueryRequest) (*client.QueryResponse, error) {
	return nil, fmt.Errorf("rest api query not implemented - this could query endpoints like GET /api/pokemon?name=%s&type=%s", query.QueryText, "fire")
}
