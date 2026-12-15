package bivia

import "context"

// DataService provides access to the data-science decision endpoint.
type DataService struct {
	client *Client
}

// Decide makes a decision based on raw numeric signals via POST /ds.
// Depending on params.Kind (or server auto-inference), the response may be a
// SetDecision, CategoricalDecision, InsightsDecision, or LocalizationDecision.
// Use DataDecision's typed accessors (AsSet, AsCategorical, AsInsights, AsLocalization)
// or inspect its fields directly.
func (s *DataService) Decide(ctx context.Context, params *DataDecisionParams, opts ...RequestOption) (*DataDecision, error) {
	return doRequestWithOpts[*DataDecision](s.client, ctx, "POST", "/ds", params, opts...)
}
