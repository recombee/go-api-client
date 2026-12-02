// This file is auto-generated

package bindings

// SearchResponse Binding
type SearchResponse struct {
	// Id of the personalized search request
	RecommId string `json:"recommId,omitempty"`
	// Results of the personalized search
	Recomms []Recommendation `json:"recomms,omitempty"`
	// How many times *Recommend Next Items* have been called for this `recommId`
	NumberNextRecommsCalls *int `json:"numberNextRecommsCalls,omitempty"`
	// Name of AB-testing group to which the request belongs if there is a custom AB-testing running.
	AbGroup *string `json:"abGroup,omitempty"`
	// Facets computed for the search results. It is returned when the `facets` parameter is used in the request (Search Items only).
	Facets FacetsResponse `json:"facets,omitempty"`
	// Total number of the items matching the request. It is returned together with `facets`, when the `facets` parameter is used in the request (Search Items only).
	TotalCount *int `json:"totalCount,omitempty"`
}
