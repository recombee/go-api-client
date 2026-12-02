// This file is auto-generated

package bindings

// FacetResult Binding
type FacetResult struct {
	// ID of the Facet.
	FacetId string `json:"facetId,omitempty"`
	// Type of the result of the facet, e.g. `values`.
	Type string `json:"type,omitempty"`
	// Values of the facet, with the number of the matching items.
	Values []FacetValueCount `json:"values,omitempty"`
	// Metadata of the Facet (the `metadata` the Facet was created with).
	Metadata *map[string]interface{} `json:"metadata,omitempty"`
}
