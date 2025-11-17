package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/instancemgmt"
	"github.com/grafana/grafana-plugin-sdk-go/data"

	"github.com/itsmylife/pokemon-datasource/pkg/client"
	"github.com/itsmylife/pokemon-datasource/pkg/client/graphql"
	"github.com/itsmylife/pokemon-datasource/pkg/models"
)

// Make sure PokemonDatasource implements required interfaces. This is important to do
// since otherwise we will only get a not implemented error response from plugin in
// runtime. In this example datasource instance implements backend.QueryDataHandler,
// backend.CheckHealthHandler interfaces. Plugin should not implement all these
// interfaces - only those which are required for a particular task.
var (
	_ backend.QueryDataHandler      = (*PokemonDatasource)(nil)
	_ backend.CheckHealthHandler    = (*PokemonDatasource)(nil)
	_ instancemgmt.InstanceDisposer = (*PokemonDatasource)(nil)
)

// NewDatasource creates a new datasource instance.
func NewDatasource(_ context.Context, settings backend.DataSourceInstanceSettings) (instancemgmt.Instance, error) {
	// Load plugin settings
	config, err := models.LoadPluginSettings(settings)
	if err != nil {
		return nil, fmt.Errorf("failed to load plugin settings: %w", err)
	}

	// Create the GraphQL client
	graphqlClient := graphql.NewClient(config.Path, config.Secrets.ApiKey)

	return &PokemonDatasource{
		client: graphqlClient,
	}, nil
}

// PokemonDatasource is an example datasource which can respond to data queries, reports
// its health and has streaming skills.
type PokemonDatasource struct {
	client client.Client
}

// Dispose here tells plugin SDK that plugin wants to clean up resources when a new instance
// created. As soon as datasource settings change detected by SDK old datasource instance will
// be disposed and a new one will be created using NewSampleDatasource factory function.
func (d *PokemonDatasource) Dispose() {
	// Clean up datasource instance resources.
}

// QueryData handles multiple queries and returns multiple responses.
// req contains the queries []DataQuery (where each query contains RefID as a unique identifier).
// The QueryDataResponse contains a map of RefID to the response for each query, and each response
// contains Frames ([]*Frame).
func (d *PokemonDatasource) QueryData(ctx context.Context, req *backend.QueryDataRequest) (*backend.QueryDataResponse, error) {
	// create response struct
	response := backend.NewQueryDataResponse()

	// loop over queries and execute them individually.
	for _, q := range req.Queries {
		res := d.query(ctx, req.PluginContext, q)

		// save the response in a hashmap
		// based on with RefID as identifier
		response.Responses[q.RefID] = res
	}

	return response, nil
}

type queryModel struct {
	QueryText     string                 `json:"queryText"`
	ActiveFilters []string               `json:"activeFilters"`
	Filters       map[string]interface{} `json:"filters"`
	Limit         int32                  `json:"limit"`
}

func (d *PokemonDatasource) query(ctx context.Context, pCtx backend.PluginContext, query backend.DataQuery) backend.DataResponse {
	var response backend.DataResponse

	// Unmarshal the JSON into our queryModel.
	var qm queryModel

	err := json.Unmarshal(query.JSON, &qm)
	if err != nil {
		return backend.ErrDataResponse(backend.StatusBadRequest, fmt.Sprintf("json unmarshal: %v", err.Error()))
	}

	// Create query request for the client
	queryReq := &client.QueryRequest{
		QueryText:     qm.QueryText,
		ActiveFilters: qm.ActiveFilters,
		Filters:       qm.Filters,
		Limit:         qm.Limit,
	}

	// Execute the query using the client
	queryResp, err := d.client.Query(ctx, queryReq)
	if err != nil {
		return backend.ErrDataResponse(backend.StatusInternal, fmt.Sprintf("failed to execute query: %v", err.Error()))
	}

	// Create data frame response.
	// For an overview on data frames and how grafana handles them:
	// https://grafana.com/developers/plugin-tools/introduction/data-frames
	frame := data.NewFrame("response")

	// Prepare data arrays for each field
	ids := make([]int32, len(queryResp.Pokemon))
	names := make([]string, len(queryResp.Pokemon))
	types := make([]string, len(queryResp.Pokemon))
	experiences := make([]int32, len(queryResp.Pokemon))
	generations := make([]string, len(queryResp.Pokemon))
	times := make([]time.Time, len(queryResp.Pokemon))

	// Fill the arrays with data
	queryTime := time.Now()
	for i, pokemon := range queryResp.Pokemon {
		ids[i] = pokemon.ID
		names[i] = pokemon.Name
		experiences[i] = pokemon.BaseExperience
		times[i] = queryTime

		// Extract primary type (first type in the list)
		if len(pokemon.PokemonTypes) > 0 && pokemon.PokemonTypes[0].Type != nil {
			types[i] = pokemon.PokemonTypes[0].Type.Name
		} else {
			types[i] = "unknown"
		}

		// Extract generation name
		if pokemon.PokemonSpecy != nil && pokemon.PokemonSpecy.Generation != nil {
			generations[i] = pokemon.PokemonSpecy.Generation.Name
		} else {
			generations[i] = "unknown"
		}
	}

	// Add fields to the frame
	frame.Fields = append(frame.Fields,
		data.NewField("time", nil, times),
		data.NewField("id", nil, ids),
		data.NewField("name", nil, names),
		data.NewField("type", nil, types),
		data.NewField("base_experience", nil, experiences),
		data.NewField("generation", nil, generations),
	)

	// Add the frames to the response.
	response.Frames = append(response.Frames, frame)

	return response
}

// CheckHealth handles health checks sent from Grafana to the plugin.
// The main use case for these health checks is the test button on the
// datasource configuration page which allows users to verify that
// a datasource is working as expected.
func (d *PokemonDatasource) CheckHealth(ctx context.Context, req *backend.CheckHealthRequest) (*backend.CheckHealthResult, error) {
	res := &backend.CheckHealthResult{}

	// Validate settings first
	config, err := models.LoadPluginSettings(*req.PluginContext.DataSourceInstanceSettings)
	if err != nil {
		res.Status = backend.HealthStatusError
		res.Message = "Unable to load settings"
		return res, nil
	}

	if config.Secrets.ApiKey == "" {
		res.Status = backend.HealthStatusError
		res.Message = "API key is missing"
		return res, nil
	}

	if config.Path == "" {
		res.Status = backend.HealthStatusError
		res.Message = "Endpoint path is missing"
		return res, nil
	}

	// Perform actual health check using the client
	healthCheckResp, err := d.client.HealthCheck(ctx)
	if err != nil {
		res.Status = backend.HealthStatusError
		res.Message = healthCheckResp.Message
		return res, nil
	}

	return &backend.CheckHealthResult{
		Status:  backend.HealthStatusOk,
		Message: healthCheckResp.Message,
	}, nil
}
