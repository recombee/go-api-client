// This file is auto-generated

package bindings

// FacetValueCount Binding
type FacetValueCount struct {
	// Value of the facet.
	Value string `json:"value,omitempty"`
	// Number of the items with the value. It is returned when the count does not exceed `exactCountThreshold` (always, with the default `0`); otherwise `lowerBound` is returned instead.
	Count *int `json:"count,omitempty"`
	// Lower bound of the number of items with the value (at least this many). It is returned instead of `count` when the count exceeds `exactCountThreshold`, and it is then equal to the threshold.
	LowerBound *int `json:"lowerBound,omitempty"`
}
