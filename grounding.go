package bivia

import "context"

// GroundingService provides access to image and video grounding endpoints.
type GroundingService struct {
	client *Client
}

// Image performs open-vocabulary visual grounding, locating objects
// matching the question in the provided images. Returns bounding boxes
// with coordinates normalized to [0, 1000].
func (s *GroundingService) Image(ctx context.Context, params *GroundImageParams, opts ...RequestOption) (*GroundDecision, error) {
	return doRequestWithOpts[*GroundDecision](s.client, ctx, "POST", "/ground", params, opts...)
}

// Video scans a video clip for objects or events matching the question via the
// unified POST /ground endpoint.
// Use Kind "object" for temporal intervals with bounding boxes, or
// "event" for onset timestamps.
func (s *GroundingService) Video(ctx context.Context, params *GroundVideoParams, opts ...RequestOption) (*VideoGroundDecision, error) {
	reqParams := params
	if params != nil && params.Question == "" && params.Query != "" {
		cp := *params
		cp.Question = params.Query
		reqParams = &cp
	}
	return doRequestWithOpts[*VideoGroundDecision](s.client, ctx, "POST", "/ground", reqParams, opts...)
}
