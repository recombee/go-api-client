// This file is auto-generated

package requests

import (
	"context"
	"fmt"
	"net/http"
	timepkg "time" // avoid collision with param name
)

// SetViewPortion Sets viewed portion of an item (for example a video or article) by a user (at a session).
// If you send a new request with the same (`userId`, `itemId`, `sessionId`), the portion gets updated.
type SetViewPortion struct {
	ApiRequest
	client ApiClient
}

// NewSetViewPortion creates SetViewPortion request.
// Sets viewed portion of an item (for example a video or article) by a user (at a session).
// If you send a new request with the same (`userId`, `itemId`, `sessionId`), the portion gets updated.
func NewSetViewPortion(client ApiClient, userId string, itemId string, portion float64) *SetViewPortion {

	bodyParameters := map[string]interface{}{
		"userId":  userId,
		"itemId":  itemId,
		"portion": portion,
	}

	queryParams := map[string]interface{}{}

	return &SetViewPortion{
		ApiRequest{
			HttpMethod:      http.MethodPost,
			Path:            fmt.Sprintf("/viewportions/"),
			BodyParameters:  bodyParameters,
			QueryParameters: queryParams,
			DefaultTimeout:  3000 * timepkg.Millisecond,
			Target:          new(string),
		},
		client,
	}
}

// SetSessionId sets the sessionId parameter.
// ID of the session in which the user viewed the item. Default is `null` (`None`, `nil`, `NULL` etc., depending on the language).
func (r *SetViewPortion) SetSessionId(sessionId string) *SetViewPortion {
	r.BodyParameters["sessionId"] = sessionId
	return r
}

// SetTimestamp sets the timestamp parameter.
// UTC timestamp of the view portion as ISO8601-1 pattern or UTC epoch time. The default value is the current time.
func (r *SetViewPortion) SetTimestamp(timestamp timepkg.Time) *SetViewPortion {
	r.BodyParameters["timestamp"] = timestamp.Unix()
	return r
}

// SetCascadeCreate sets the cascadeCreate parameter.
// Sets whether the given user/item should be created if not present in the database.
func (r *SetViewPortion) SetCascadeCreate(cascadeCreate bool) *SetViewPortion {
	r.BodyParameters["cascadeCreate"] = cascadeCreate
	return r
}

// SetRecommId sets the recommId parameter.
// If this view portion is based on a recommendation request, `recommId` is the id of the clicked recommendation.
func (r *SetViewPortion) SetRecommId(recommId string) *SetViewPortion {
	r.BodyParameters["recommId"] = recommId
	return r
}

// SetAdditionalData sets the additionalData parameter.
// Additional data associated with the interaction. The expected structure is defined for specific use cases and will be provided by the Recombee Support team when applicable.
func (r *SetViewPortion) SetAdditionalData(additionalData map[string]interface{}) *SetViewPortion {
	r.BodyParameters["additionalData"] = additionalData
	return r
}

// SetAutoPresented sets the autoPresented parameter.
// Indicates whether the item was automatically presented to the user (e.g., in a swiping feed) or explicitly requested by the user (e.g., by clicking on a link). Defaults to `false`.
func (r *SetViewPortion) SetAutoPresented(autoPresented bool) *SetViewPortion {
	r.BodyParameters["autoPresented"] = autoPresented
	return r
}

// SetTimeSpent sets the timeSpent parameter.
// The duration (in seconds) that the user viewed the item. In update requests, this value may only increase and is required only if it has changed.
func (r *SetViewPortion) SetTimeSpent(timeSpent float64) *SetViewPortion {
	r.BodyParameters["timeSpent"] = timeSpent
	return r
}

// Sends the request to the Recombee API using the specified Context
func (r *SetViewPortion) SendWithContext(ctx context.Context) (string, error) {
	err := r.client.SendRequestWithContext(ctx, &r.ApiRequest)
	if err != nil {
		return "", err
	}
	return *(r.ApiRequest.Target.(*string)), err
}

// Sends the request to the Recombee API
func (r *SetViewPortion) Send() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.ApiRequest.DefaultTimeout)
	defer cancel()
	return r.SendWithContext(ctx)
}
