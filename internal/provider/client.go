package provider

import (
	"context"
	"net/http"
	"time"

	"github.com/ezoidc/ezoidc/pkg/client"
	"github.com/ezoidc/ezoidc/pkg/models"
)

// Variables is the fetched set of variables.
type Variables struct {
	Values  map[string]string
	Exports map[string]string
}

type apiClient struct {
	api   *client.APIClient
	token string
}

// newAPIClient creates a new ezoidc API client.
func newAPIClient(baseURL, token string) *apiClient {
	return &apiClient{
		api: client.NewAPIClient(&http.Client{
			Timeout: 30 * time.Second,
		}, baseURL),
		token: token,
	}
}

// GetVariables fetches all variables allowed for the token, with the given
// policy parameters.
func (c *apiClient) GetVariables(ctx context.Context, params map[string]string) (*Variables, error) {
	requestParams := make(map[string]any, len(params))
	for key, value := range params {
		requestParams[key] = value
	}

	response, err := c.api.GetVariables(ctx, &models.VariablesRequest{
		Token:  c.token,
		Params: requestParams,
	})
	if err != nil {
		return nil, err
	}

	result := &Variables{
		Values:  make(map[string]string, len(response.Variables)),
		Exports: make(map[string]string),
	}
	for _, variable := range response.Variables {
		if variable.Name != "" {
			result.Values[variable.Name] = variable.Value.String
		}
		if variable.Export != "" {
			result.Exports[variable.Export] = variable.Value.String
		}
	}
	return result, nil
}
