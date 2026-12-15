package bivia

import "context"

// ExtractService provides access to the extract endpoint.
type ExtractService struct {
	client *Client
}

// Extract extracts the exact value of one field (params.Question) or multiple
// fields (params.Fields) from a document.
// Single-field responses populate ExtractDecision's flat fields (Field, Value, Start,
// End, Confidence, Found, Truncated); multi-field responses populate Values.
func (s *ExtractService) Extract(ctx context.Context, params *ExtractParams, opts ...RequestOption) (*ExtractDecision, error) {
	return doRequestWithOpts[*ExtractDecision](s.client, ctx, "POST", "/extract", params, opts...)
}
