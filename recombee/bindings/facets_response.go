// This file is auto-generated

package bindings

// FacetsResponse Binding
type FacetsResponse struct {
	// Results of the facets, one entry for each facet requested in the `list` of the `facets` parameter.
	Values []FacetResult `json:"values,omitempty"`
	// The selection of the user from the request, keyed by the facet ID (echoed in the response).
	// Each entry has either the `values` field (the selected values) or the `range` field (an object with the numeric fields `from` and `to`, for numeric facets).
	SelectedValues *map[string]interface{} `json:"selectedValues,omitempty"`
}
