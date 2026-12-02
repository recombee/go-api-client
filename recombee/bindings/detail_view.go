// This file is auto-generated

package bindings

import (
	"encoding/json"
	"math"
	"time"
)

// DetailView Binding
type DetailView struct {
	// User who viewed the item
	UserId string `json:"userId,omitempty"`
	// Viewed item
	ItemId string `json:"itemId,omitempty"`
	// UTC timestamp of the view as ISO8601-1 pattern or UTC epoch time. The default value is the current time.
	Timestamp *time.Time `json:"timestamp,omitempty"`
	// Duration of the view
	Duration *int `json:"duration,omitempty"`
	// If this detail view is based on a recommendation request, `recommId` is the id of the clicked recommendation.
	RecommId *string `json:"recommId,omitempty"`
	// Additional data associated with the interaction. The expected structure is defined for specific use cases and will be provided by the Recombee Support team when applicable.
	AdditionalData *map[string]interface{} `json:"additionalData,omitempty"`
	// Indicates whether the item was automatically presented to the user (e.g., in a swiping feed) or explicitly requested by the user (e.g., by clicking on a link). Defaults to `false`.
	AutoPresented *bool `json:"autoPresented,omitempty"`
}

// Support both ISO 8601 and epoch time
func (b *DetailView) UnmarshalJSON(data []byte) error {
	type Alias DetailView
	temp := &struct {
		Timestamp *json.RawMessage `json:"timestamp,omitempty"`
		*Alias
	}{
		Alias: (*Alias)(b),
	}

	if err := json.Unmarshal(data, &temp); err != nil {
		return err
	}

	if temp.Timestamp != nil {
		var ts time.Time
		// Attempt to unmarshal as string (ISO 8601 format)
		if err := json.Unmarshal(*temp.Timestamp, &ts); err != nil {
			// If it fails, try to unmarshal as float64 (epoch time)
			var epoch float64
			if err := json.Unmarshal(*temp.Timestamp, &epoch); err != nil {
				return err
			}
			// Convert epoch to *time.Time
			sec, dec := math.Modf(epoch)
			ts = time.Unix(int64(sec), int64(dec*(1e9)))
		}
		b.Timestamp = &ts
	}

	return nil
}
