package bivia

import "context"

// ServiceService provides access to service health and readiness endpoints.
type ServiceService struct {
	client *Client
}

// Health returns service health, readiness, model version, and capabilities.
func (s *ServiceService) Health(ctx context.Context) (*Health, error) {
	return doRequest[*Health](s.client, ctx, "GET", "/health", nil)
}

// Ready returns whether the service is ready to serve decisions.
// Note: HTTP 503 responses are retried automatically according to the client's
// retry policy; configure WithMaxRetries(0) if you want immediate 503 probes.
func (s *ServiceService) Ready(ctx context.Context) (*Readiness, error) {
	return doRequest[*Readiness](s.client, ctx, "GET", "/ready", nil)
}
