package graphql

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/itsmylife/pokemon-datasource/pkg/client"
)

const (
	// ZapdosID is the Pokédex number for Zapdos
	ZapdosID = 145
)

// GraphQLClient is a GraphQL client that implements the client.Client interface
type GraphQLClient struct {
	endpoint string
	apiKey   string
	client   *http.Client
}

// NewClient creates a new GraphQL client
func NewClient(endpoint, apiKey string) client.Client {
	return &GraphQLClient{
		endpoint: endpoint,
		apiKey:   apiKey,
		client:   &http.Client{},
	}
}

// Request represents a GraphQL request
type Request struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables,omitempty"`
}

// Response represents a GraphQL response
type Response struct {
	Data   json.RawMessage `json:"data"`
	Errors []GraphQLError  `json:"errors,omitempty"`
}

// GraphQLError represents a GraphQL error
type GraphQLError struct {
	Message string        `json:"message"`
	Path    []interface{} `json:"path,omitempty"`
}

// Do executes a GraphQL query
func (c *GraphQLClient) Do(ctx context.Context, query string, variables map[string]interface{}) (*Response, error) {
	req := Request{
		Query:     query,
		Variables: variables,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.endpoint, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	httpResp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(httpResp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", httpResp.StatusCode, string(bodyBytes))
	}

	var response Response
	if err := json.NewDecoder(httpResp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(response.Errors) > 0 {
		return &response, fmt.Errorf("graphql errors: %v", response.Errors)
	}

	return &response, nil
}

// ZapdosHealthCheckData represents the data structure for the health check query
type ZapdosHealthCheckData struct {
	Pokemon []struct {
		ID int `json:"id"`
	} `json:"pokemon"`
}

// HealthCheck performs a health check by querying for Zapdos
func (c *GraphQLClient) HealthCheck(ctx context.Context) (*client.HealthCheckResponse, error) {
	// Create a context with timeout for the health check
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// GraphQL query to check if we can fetch Zapdos
	query := `query GetZapdosDetails {
				pokemon(where: { name: { _eq: "zapdos" } }) {
					id
				}
			}`

	// Execute the query
	resp, err := c.Do(ctx, query, nil)
	if err != nil {
		return &client.HealthCheckResponse{
			Status:  "error",
			Message: fmt.Sprintf("Failed to execute health check query: %v", err),
		}, err
	}

	// Parse the response data
	var data ZapdosHealthCheckData
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		return &client.HealthCheckResponse{
			Status:  "error",
			Message: fmt.Sprintf("Failed to parse health check response: %v", err),
		}, err
	}

	// Verify that we got results
	if len(data.Pokemon) == 0 {
		return &client.HealthCheckResponse{
			Status:  "error",
			Message: "Health check failed: Zapdos not found in the database",
		}, fmt.Errorf("zapdos not found")
	}

	// Verify that the ID is correct (Zapdos should have ID 145)
	zapdosID := data.Pokemon[0].ID
	if zapdosID != ZapdosID {
		return &client.HealthCheckResponse{
			Status:  "error",
			Message: fmt.Sprintf("Health check failed: Expected Zapdos with ID %d, but got ID %d", ZapdosID, zapdosID),
		}, fmt.Errorf("unexpected zapdos id: got %d, expected %d", zapdosID, ZapdosID)
	}

	// Success - we found Zapdos with the correct ID
	return &client.HealthCheckResponse{
		Status:  "ok",
		Message: fmt.Sprintf("Data source is working - Successfully retrieved Zapdos (ID: %d)", zapdosID),
	}, nil
}

// Query executes a Pokemon query with filters
func (c *GraphQLClient) Query(ctx context.Context, queryReq *client.QueryRequest) (*client.QueryResponse, error) {
	// Create a context with timeout for the query
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Build the GraphQL query dynamically based on filters
	query := c.buildPokemonQuery(queryReq)

	// Execute the query
	resp, err := c.Do(ctx, query, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to execute pokemon query: %w", err)
	}

	// Parse the response data
	var data struct {
		Pokemon []client.Pokemon `json:"pokemon"`
	}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		return nil, fmt.Errorf("failed to parse pokemon query response: %w", err)
	}

	return &client.QueryResponse{
		Pokemon: data.Pokemon,
	}, nil
}

// buildPokemonQuery builds a GraphQL query based on the query request
func (c *GraphQLClient) buildPokemonQuery(queryReq *client.QueryRequest) string {
	// Start with base query
	query := `query GetPokemon {
  pokemon(`

	// Add name filter if queryText is provided (using _ilike for partial matching with wildcards)
	conditions := []string{}
	if queryReq.QueryText != "" {
		// Add % wildcards for partial matching (e.g., "pik" becomes "%pik%")
		conditions = append(conditions, fmt.Sprintf(`
      name: {
        _ilike: "%%%s%%"
      }`, queryReq.QueryText))
	}

	// Add additional filters
	for filterType, value := range queryReq.Filters {
		switch filterType {
		case "type":
			if strVal, ok := value.(string); ok && strVal != "" {
				conditions = append(conditions, fmt.Sprintf(`
      pokemontypes: {
        type: {
          name: { _eq: "%s" }
        }
      }`, strVal))
			}
		case "experience":
			if intVal, ok := value.(int); ok && intVal > 0 {
				conditions = append(conditions, fmt.Sprintf(`
      base_experience: { _gte: %d }`, intVal))
			} else if floatVal, ok := value.(float64); ok && floatVal > 0 {
				conditions = append(conditions, fmt.Sprintf(`
      base_experience: { _gte: %d }`, int(floatVal)))
			}
		case "generation":
			if intVal, ok := value.(int); ok && intVal > 0 {
				conditions = append(conditions, fmt.Sprintf(`
      pokemonspecy: {
        generation: {
          name: { _eq: "generation-%s" }
        }
      }`, fmt.Sprintf("%s", romanNumerals[intVal])))
			} else if floatVal, ok := value.(float64); ok && floatVal > 0 {
				genInt := int(floatVal)
				conditions = append(conditions, fmt.Sprintf(`
      pokemonspecy: {
        generation: {
          name: { _eq: "generation-%s" }
        }
      }`, fmt.Sprintf("%s", romanNumerals[genInt])))
			}
		}
	}

	// Add where clause only if there are conditions
	if len(conditions) > 0 {
		query += `
    where: {`
		// Join all conditions
		for _, condition := range conditions {
			query += condition
		}
		query += `
    }`
	}

	// Add limit
	limit := queryReq.Limit
	if limit <= 0 {
		limit = 20 // Default limit
	}
	query += fmt.Sprintf(`
    limit: %d
  ) {
    id
    name
    base_experience
    pokemonspecy {
      generation {
        name
      }
    }
    pokemontypes {
      type {
        id
        name
      }
    }
  }
}`, limit)

	return query
}

// romanNumerals maps generation numbers to roman numerals used in the API
var romanNumerals = map[int]string{
	1: "i",
	2: "ii",
	3: "iii",
	4: "iv",
	5: "v",
	6: "vi",
	7: "vii",
	8: "viii",
	9: "ix",
}
