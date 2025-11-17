package client

import (
	"context"
)

// Client interface defines the operations for the Pokemon datasource client
type Client interface {
	HealthCheck(ctx context.Context) (*HealthCheckResponse, error)
	Query(ctx context.Context, query *QueryRequest) (*QueryResponse, error)
}

// HealthCheckResponse represents the response from a health check
type HealthCheckResponse struct {
	Status  string
	Message string
}

// QueryRequest represents a query request
type QueryRequest struct {
	QueryText     string
	ActiveFilters []string
	Filters       map[string]interface{}
	Limit         int32
}

// Pokemon represents a Pokemon entity
type Pokemon struct {
	ID             int32         `json:"id"`
	Name           string        `json:"name"`
	BaseExperience int32         `json:"base_experience"`
	PokemonSpecy   *PokemonSpecy `json:"pokemonspecy"`
	PokemonTypes   []PokemonType `json:"pokemontypes"`
}

// PokemonSpecy represents the Pokemon species with generation info
type PokemonSpecy struct {
	Generation *Generation `json:"generation"`
}

// Generation represents a Pokemon generation
type Generation struct {
	Name string `json:"name"`
}

// PokemonType represents the type relationship
type PokemonType struct {
	Type *Type `json:"type"`
}

// Type represents a Pokemon type
type Type struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// QueryResponse represents a query response
type QueryResponse struct {
	Pokemon []Pokemon
}
