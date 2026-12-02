// This file is auto-generated

package bindings

// Facet Binding
type Facet struct {
	// ID of the Facet. It is also the ID of the item property or of the Segmentation that is the source of the Facet.
	FacetId string `json:"facetId,omitempty"`
	// Type of the source of the Facet: `itemProperty` or `itemSegmentation`.
	SourceType string `json:"sourceType,omitempty"`
	// Human-readable name of the Facet.
	Label string `json:"label,omitempty"`
	// Arbitrary JSON object with additional data attached to the Facet (or null).
	Metadata *map[string]interface{} `json:"metadata,omitempty"`
	// Whether the Facet is accepted in the `facets` parameter of the Search Items request.
	Enabled bool `json:"enabled,omitempty"`
}
