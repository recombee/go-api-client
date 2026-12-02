// This file is auto-generated

package requests

import (
	"context"
	"fmt"
	"net/http"
	timepkg "time" // avoid collision with param name
)

// CreateFacet Creates a Facet, which makes an [item property](https://docs.recombee.com/api/item-properties) or an [item Segmentation](https://docs.recombee.com/api/segmentations) available for [faceted search](https://docs.recombee.com/api/search#request-search-items).
// The source of the Facet must already exist. The `facetId` is also the ID of the source (the item property or the Segmentation), and the source cannot be changed afterwards.
type CreateFacet struct {
	ApiRequest
	client ApiClient
}

// NewCreateFacet creates CreateFacet request.
// Creates a Facet, which makes an [item property](https://docs.recombee.com/api/item-properties) or an [item Segmentation](https://docs.recombee.com/api/segmentations) available for [faceted search](https://docs.recombee.com/api/search#request-search-items).
// The source of the Facet must already exist. The `facetId` is also the ID of the source (the item property or the Segmentation), and the source cannot be changed afterwards.
func NewCreateFacet(client ApiClient, facetId string, sourceType string, label string) *CreateFacet {

	bodyParameters := map[string]interface{}{
		"sourceType": sourceType,
		"label":      label,
	}

	queryParams := map[string]interface{}{}

	return &CreateFacet{
		ApiRequest{
			HttpMethod:      http.MethodPut,
			Path:            fmt.Sprintf("/facets/%s", facetId),
			BodyParameters:  bodyParameters,
			QueryParameters: queryParams,
			DefaultTimeout:  10000 * timepkg.Millisecond,
			Target:          new(string),
		},
		client,
	}
}

// SetMetadata sets the metadata parameter.
// Arbitrary JSON object with additional data attached to the Facet.
func (r *CreateFacet) SetMetadata(metadata map[string]interface{}) *CreateFacet {
	r.BodyParameters["metadata"] = metadata
	return r
}

// SetEnabled sets the enabled parameter.
// Only enabled Facets are accepted in the `facets` parameter of the Search Items request. Default - `true`.
func (r *CreateFacet) SetEnabled(enabled bool) *CreateFacet {
	r.BodyParameters["enabled"] = enabled
	return r
}

// Sends the request to the Recombee API using the specified Context
func (r *CreateFacet) SendWithContext(ctx context.Context) (string, error) {
	err := r.client.SendRequestWithContext(ctx, &r.ApiRequest)
	if err != nil {
		return "", err
	}
	return *(r.ApiRequest.Target.(*string)), err
}

// Sends the request to the Recombee API
func (r *CreateFacet) Send() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.ApiRequest.DefaultTimeout)
	defer cancel()
	return r.SendWithContext(ctx)
}
