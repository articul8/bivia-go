package bivia

import "context"

// AudioService provides access to the audio attribute classification endpoint.
type AudioService struct {
	client *Client
}

// Attribute classifies an audio clip for emotion, recording condition, or sound events.
// Pass the audio clip in params.Audio or attach it via WithFile("audio", filename, reader).
func (s *AudioService) Attribute(ctx context.Context, params *AudioAttributeParams, opts ...RequestOption) (*AudioAttributeDecision, error) {
	return doRequestWithOpts[*AudioAttributeDecision](s.client, ctx, "POST", "/audio/attribute", params, opts...)
}
