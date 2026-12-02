// This file is auto-generated

package bindings

// FacetsRequest Binding
type FacetsRequest struct {
	// IDs of the facets to compute. The list must not be empty and must not contain duplicates.
	List *[]string `json:"list,omitempty"`
	// The current selection of the user, keyed by the facet ID. The selection narrows the results and is echoed in the response.
	// Each entry has one of the following fields:
	// - `values`: the selected values (array of strings, at least one). This is the only option for non-numeric facets.
	// - `range`: an object with the numeric fields `from` and `to`, for numeric facets only. At least one bound is required and `from` must not be greater than `to`.
	SelectedValues *map[string]interface{} `json:"selectedValues,omitempty"`
	// Default maximum number of values returned for each facet.
	MaxValuesPerFacet *int `json:"maxValuesPerFacet,omitempty"`
	// Default ordering of the facet values. The strategy is selected by the `mode` field. Default - `count`.
	// - `mode` = `count`: the highest count first.
	// - `mode` = `alphabetical`: the value ascending, in byte order.
	// - `mode` = `static`: exactly the values given in the required `order` field (array of strings), in that order.
	ValuesSortStrategy *map[string]interface{} `json:"valuesSortStrategy,omitempty"`
	// Default [ReQL](https://docs.recombee.com/reql_filtering_and_boosting#filtering) filter applied to the values of every values facet. The candidate value is available as `'facetValue'`, for example `'facetValue' != "Unknown"` keeps all values except `Unknown`.
	ValueFilter *string `json:"valueFilter,omitempty"`
	// Overrides of the global settings for individual facets, keyed by the facet ID. Only the fields given in an entry override the global ones.
	// Each entry may contain the following fields:
	// - `maxValuesPerFacet`: the maximum number of values for this facet.
	// - `valuesSortStrategy`: the ordering of values for this facet (same format as the global one).
	// - `valueFilter`: replaces the global `valueFilter` for this facet.
	// - `applyGlobalValueFilter`: `false` opts this facet out of the global `valueFilter`. `true` cannot be combined with the facet's own `valueFilter`.
	// - `pinnedValues`: values placed first, in the given order (array of strings, up to 5000). They are still subject to the filter and to the maximum number of values.
	// - `bucketing`: turns the facet into a range facet by grouping its values into buckets. Only for numeric facets.
	// - `selectedValuesOperator`: how several selected values are combined, `or` (default, at least one of them) or `and` (all of them).
	// - `disjunctive`: overrides the global value for this facet.
	// - `exactCountThreshold`: overrides the global value for this facet.
	// The `bucketing` object is selected by the `mode` field:
	// - `mode` = `count`: buckets with about the same number of items. `numBuckets` is an upper bound (default `10`), because equal boundaries are merged.
	// - `mode` = `minmax`: equal-width buckets. Takes `numBuckets` (default `10`) and optional `minValue` and `maxValue`, which override the minimum and maximum of the data.
	// - `mode` = `custom`: your own buckets given in `buckets`, an array of objects with the numeric fields `from` and `to` (at least one, `from` must not be greater than `to`). Each bucket is counted independently, so overlapping buckets double-count and gaps are ignored.
	PerFacetSettings *map[string]interface{} `json:"perFacetSettings,omitempty"`
	// If `true`, the counts of each facet ignore the selection made in that facet, so its other values stay visible. Selections in the other facets still apply. This changes the counts only, not the returned items. Default - `true`.
	Disjunctive *bool `json:"disjunctive,omitempty"`
	// The largest count that is computed exactly, for facet counts and `totalCount`. A count at or below the threshold is returned as `count`. A larger count is capped at the threshold and returned as `lowerBound` ("at least this many") instead of `count`. `0` (default) means everything is exact, but slower.
	ExactCountThreshold *int `json:"exactCountThreshold,omitempty"`
}
