package bivia

import (
	"context"
	"errors"
)

// DecisionsService provides access to the six decision endpoints:
// Boolean, Choice, Create (decide), Score, MultiSelect (set), and Span,
// plus question-array batch helpers (*Batch) returning QuestionBatchResponse.
type DecisionsService struct {
	client *Client
}

var (
	errBatchQuestionsRequired    = errors.New("bivia: params.Questions must be non-empty for *Batch methods")
	errSingleQuestionsNotAllowed = errors.New("bivia: use the corresponding *Batch method when setting params.Questions")
)

// Boolean makes a yes/no decision with calibrated probability.
func (s *DecisionsService) Boolean(ctx context.Context, params *BooleanParams, opts ...RequestOption) (*CategoricalDecision, error) {
	if params != nil && len(params.Questions) > 0 {
		return nil, errSingleQuestionsNotAllowed
	}
	return doRequestWithOpts[*CategoricalDecision](s.client, ctx, "POST", "/boolean", params, opts...)
}

// BooleanBatch evaluates multiple yes/no questions against the same context in one request.
// Set params.Questions to the list of questions.
func (s *DecisionsService) BooleanBatch(ctx context.Context, params *BooleanParams, opts ...RequestOption) (*QuestionBatchResponse, error) {
	if params == nil || len(params.Questions) == 0 {
		return nil, errBatchQuestionsRequired
	}
	return doRequestWithOpts[*QuestionBatchResponse](s.client, ctx, "POST", "/boolean", params, opts...)
}

// Choice picks one option from a list of choices (2-26 items).
func (s *DecisionsService) Choice(ctx context.Context, params *ChoiceParams, opts ...RequestOption) (*CategoricalDecision, error) {
	if params != nil && len(params.Questions) > 0 {
		return nil, errSingleQuestionsNotAllowed
	}
	return doRequestWithOpts[*CategoricalDecision](s.client, ctx, "POST", "/choice", params, opts...)
}

// ChoiceBatch evaluates multiple pick-one questions against the same context in one request.
// Set params.Questions to the list of questions.
func (s *DecisionsService) ChoiceBatch(ctx context.Context, params *ChoiceParams, opts ...RequestOption) (*QuestionBatchResponse, error) {
	if params == nil || len(params.Questions) == 0 {
		return nil, errBatchQuestionsRequired
	}
	return doRequestWithOpts[*QuestionBatchResponse](s.client, ctx, "POST", "/choice", params, opts...)
}

// Create auto-detects the best decision type from the question (or spoken audio command).
// Use Outcomes to constrain the options; otherwise the model infers them.
// Depending on the routed type, use DecideDecision's typed accessors (AsCategorical,
// AsScore, AsSet, AsSpan, AsGround) or inspect its fields directly.
func (s *DecisionsService) Create(ctx context.Context, params *DecideParams, opts ...RequestOption) (*DecideDecision, error) {
	if params != nil && len(params.Questions) > 0 {
		return nil, errSingleQuestionsNotAllowed
	}
	return doRequestWithOpts[*DecideDecision](s.client, ctx, "POST", "/decide", params, opts...)
}

// CreateBatch evaluates multiple auto-routed questions against the same context in one request.
// Set params.Questions to the list of questions.
func (s *DecisionsService) CreateBatch(ctx context.Context, params *DecideParams, opts ...RequestOption) (*QuestionBatchResponse, error) {
	if params == nil || len(params.Questions) == 0 {
		return nil, errBatchQuestionsRequired
	}
	return doRequestWithOpts[*QuestionBatchResponse](s.client, ctx, "POST", "/decide", params, opts...)
}

// Score returns a numeric value on a scale with per-level probability mass.
func (s *DecisionsService) Score(ctx context.Context, params *ScoreParams, opts ...RequestOption) (*ScoreDecision, error) {
	if params != nil && len(params.Questions) > 0 {
		return nil, errSingleQuestionsNotAllowed
	}
	return doRequestWithOpts[*ScoreDecision](s.client, ctx, "POST", "/score", params, opts...)
}

// ScoreBatch evaluates multiple score questions against the same context in one request.
// Set params.Questions to the list of questions.
func (s *DecisionsService) ScoreBatch(ctx context.Context, params *ScoreParams, opts ...RequestOption) (*QuestionBatchResponse, error) {
	if params == nil || len(params.Questions) == 0 {
		return nil, errBatchQuestionsRequired
	}
	return doRequestWithOpts[*QuestionBatchResponse](s.client, ctx, "POST", "/score", params, opts...)
}

// MultiSelect selects zero or more options from a list (independent yes/no per option).
func (s *DecisionsService) MultiSelect(ctx context.Context, params *SetParams, opts ...RequestOption) (*SetDecision, error) {
	if params != nil && len(params.Questions) > 0 {
		return nil, errSingleQuestionsNotAllowed
	}
	return doRequestWithOpts[*SetDecision](s.client, ctx, "POST", "/set", params, opts...)
}

// MultiSelectBatch evaluates multiple multi-select questions against the same context in one request.
// Set params.Questions to the list of questions.
func (s *DecisionsService) MultiSelectBatch(ctx context.Context, params *SetParams, opts ...RequestOption) (*QuestionBatchResponse, error) {
	if params == nil || len(params.Questions) == 0 {
		return nil, errBatchQuestionsRequired
	}
	return doRequestWithOpts[*QuestionBatchResponse](s.client, ctx, "POST", "/set", params, opts...)
}

// Span locates text spans in the input that answer the question.
// Note: /span always runs in fast mode.
func (s *DecisionsService) Span(ctx context.Context, params *SpanParams, opts ...RequestOption) (*SpanDecision, error) {
	if params != nil && len(params.Questions) > 0 {
		return nil, errSingleQuestionsNotAllowed
	}
	return doRequestWithOpts[*SpanDecision](s.client, ctx, "POST", "/span", params, opts...)
}

// SpanBatch evaluates multiple span questions against the same context in one request.
// Set params.Questions to the list of questions.
func (s *DecisionsService) SpanBatch(ctx context.Context, params *SpanParams, opts ...RequestOption) (*QuestionBatchResponse, error) {
	if params == nil || len(params.Questions) == 0 {
		return nil, errBatchQuestionsRequired
	}
	return doRequestWithOpts[*QuestionBatchResponse](s.client, ctx, "POST", "/span", params, opts...)
}
