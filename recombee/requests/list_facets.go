// This file is auto-generated

package requests

import (
	"context"
	"fmt"
	"github.com/recombee/go-api-client/v6/recombee/bindings"
	"net/http"
	timepkg "time" // avoid collision with param name
)

// ListFacets Gets the list of all the Facets in your database, including the disabled ones.
type ListFacets struct {
	ApiRequest
	client ApiClient
}

// NewListFacets creates ListFacets request.
// Gets the list of all the Facets in your database, including the disabled ones.
func NewListFacets(client ApiClient) *ListFacets {

	bodyParameters := map[string]interface{}{}

	queryParams := map[string]interface{}{}

	return &ListFacets{
		ApiRequest{
			HttpMethod:      http.MethodGet,
			Path:            fmt.Sprintf("/facets/list/"),
			BodyParameters:  bodyParameters,
			QueryParameters: queryParams,
			DefaultTimeout:  10000 * timepkg.Millisecond,
			Target:          new(bindings.ListFacetsResponse),
		},
		client,
	}
}

// Sends the request to the Recombee API using the specified Context
func (r *ListFacets) SendWithContext(ctx context.Context) (bindings.ListFacetsResponse, error) {
	err := r.client.SendRequestWithContext(ctx, &r.ApiRequest)
	if err != nil {
		return bindings.ListFacetsResponse{}, err
	}
	return *(r.ApiRequest.Target.(*bindings.ListFacetsResponse)), err
}

// Sends the request to the Recombee API
func (r *ListFacets) Send() (bindings.ListFacetsResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.ApiRequest.DefaultTimeout)
	defer cancel()
	return r.SendWithContext(ctx)
}
