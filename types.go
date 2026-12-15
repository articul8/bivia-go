// Package bivia provides a Go client for the Bivia calibrated decision API.
package bivia

import (
	"encoding/json"
	"errors"
	"fmt"
)

// ── Input references ──────────────────────────────────────────────

// ImageRef is a reference to an image, either by URL or base64-encoded bytes.
type ImageRef struct {
	URL  string `json:"url,omitempty"`
	B64  string `json:"b64,omitempty"`
	MIME string `json:"mime,omitempty"`
}

// AudioRef is a reference to an audio clip, either by URL or base64-encoded bytes.
type AudioRef struct {
	URL  string `json:"url,omitempty"`
	B64  string `json:"b64,omitempty"`
	MIME string `json:"mime,omitempty"`
}

// DocumentRef is a reference to a document for text extraction.
type DocumentRef struct {
	URL      string `json:"url,omitempty"`
	B64      string `json:"b64,omitempty"`
	Filename string `json:"filename,omitempty"`
	MIME     string `json:"mime,omitempty"`
}

// VideoRef is a reference to a video clip.
type VideoRef struct {
	URL     string `json:"url,omitempty"`
	B64     string `json:"b64,omitempty"`
	MIME    string `json:"mime,omitempty"`
	MaxEdge *int   `json:"max_edge,omitempty"`
}

// SignalRef is a raw numeric signal for data-science decisions.
// Data accepts 1-D ([]float64), 2-D ([][]float64), base64-encoded float array (string),
// or nil when uploading signal data via multipart WithFile("signal", ...).
type SignalRef struct {
	Name     string   `json:"name,omitempty"`
	Data     any      `json:"data,omitempty"`
	Channels *int     `json:"channels,omitempty"`
	Fs       *float64 `json:"fs,omitempty"`
	Dtype    string   `json:"dtype,omitempty"`
}

// ── Decision request params ───────────────────────────────────────

// BooleanParams are the parameters for a yes/no decision.
// Set Question for a single question, or Questions for question-array batching
// (used with Decisions.BooleanBatch).
type BooleanParams struct {
	Question     string        `json:"question"`
	Questions    []string      `json:"-"`
	State        string        `json:"state,omitempty"`
	Images       []ImageRef    `json:"images,omitempty"`
	Audio        []AudioRef    `json:"audio,omitempty"`
	Documents    []DocumentRef `json:"documents,omitempty"`
	Domain       *string       `json:"domain,omitempty"`
	Mode         *string       `json:"mode,omitempty"`
	Think        *bool         `json:"think,omitempty"`
	AllowAbstain *bool         `json:"allow_abstain,omitempty"`
}

// MarshalJSON serializes Question as []string when Questions is non-empty.
func (p BooleanParams) MarshalJSON() ([]byte, error) {
	type alias BooleanParams
	if len(p.Questions) > 0 {
		return json.Marshal(struct {
			Question []string `json:"question"`
			alias
		}{Question: p.Questions, alias: alias(p)})
	}
	return json.Marshal(alias(p))
}

// ChoiceParams are the parameters for a pick-one decision.
// Set Question for a single question, or Questions for question-array batching
// (used with Decisions.ChoiceBatch).
type ChoiceParams struct {
	Question     string        `json:"question"`
	Questions    []string      `json:"-"`
	Choices      []any         `json:"choices"`
	State        string        `json:"state,omitempty"`
	Images       []ImageRef    `json:"images,omitempty"`
	Audio        []AudioRef    `json:"audio,omitempty"`
	Documents    []DocumentRef `json:"documents,omitempty"`
	Domain       *string       `json:"domain,omitempty"`
	Mode         *string       `json:"mode,omitempty"`
	Think        *bool         `json:"think,omitempty"`
	AllowAbstain *bool         `json:"allow_abstain,omitempty"`
}

// MarshalJSON serializes Question as []string when Questions is non-empty.
func (p ChoiceParams) MarshalJSON() ([]byte, error) {
	type alias ChoiceParams
	if len(p.Questions) > 0 {
		return json.Marshal(struct {
			Question []string `json:"question"`
			alias
		}{Question: p.Questions, alias: alias(p)})
	}
	return json.Marshal(alias(p))
}

// DecideParams are the parameters for an auto-detect decision.
// Question may be omitted when Audio carries a spoken command.
// Set Questions for question-array batching (used with Decisions.CreateBatch).
type DecideParams struct {
	Question     string        `json:"question,omitempty"`
	Questions    []string      `json:"-"`
	State        string        `json:"state,omitempty"`
	Outcomes     []any         `json:"outcomes,omitempty"`
	Images       []ImageRef    `json:"images,omitempty"`
	Audio        []AudioRef    `json:"audio,omitempty"`
	Documents    []DocumentRef `json:"documents,omitempty"`
	Domain       *string       `json:"domain,omitempty"`
	Mode         *string       `json:"mode,omitempty"`
	Think        *bool         `json:"think,omitempty"`
	AllowAbstain *bool         `json:"allow_abstain,omitempty"`
}

// MarshalJSON serializes Question as []string when Questions is non-empty.
func (p DecideParams) MarshalJSON() ([]byte, error) {
	type alias DecideParams
	if len(p.Questions) > 0 {
		return json.Marshal(struct {
			Question []string `json:"question"`
			alias
		}{Question: p.Questions, alias: alias(p)})
	}
	return json.Marshal(alias(p))
}

// ScoreParams are the parameters for a numeric score decision.
// Set Question for a single question, or Questions for question-array batching
// (used with Decisions.ScoreBatch).
type ScoreParams struct {
	Question     string        `json:"question"`
	Questions    []string      `json:"-"`
	State        string        `json:"state,omitempty"`
	Range        []float64     `json:"range,omitempty"`
	Buckets      *int          `json:"buckets,omitempty"`
	Images       []ImageRef    `json:"images,omitempty"`
	Audio        []AudioRef    `json:"audio,omitempty"`
	Documents    []DocumentRef `json:"documents,omitempty"`
	Domain       *string       `json:"domain,omitempty"`
	Mode         *string       `json:"mode,omitempty"`
	Think        *bool         `json:"think,omitempty"`
	AllowAbstain *bool         `json:"allow_abstain,omitempty"`
}

// MarshalJSON serializes Question as []string when Questions is non-empty.
func (p ScoreParams) MarshalJSON() ([]byte, error) {
	type alias ScoreParams
	if len(p.Questions) > 0 {
		return json.Marshal(struct {
			Question []string `json:"question"`
			alias
		}{Question: p.Questions, alias: alias(p)})
	}
	return json.Marshal(alias(p))
}

// SetParams are the parameters for a multi-select decision.
// Set Question for a single question, or Questions for question-array batching
// (used with Decisions.MultiSelectBatch).
type SetParams struct {
	Question     string        `json:"question"`
	Questions    []string      `json:"-"`
	Options      []any         `json:"options"`
	State        string        `json:"state,omitempty"`
	Images       []ImageRef    `json:"images,omitempty"`
	Audio        []AudioRef    `json:"audio,omitempty"`
	Documents    []DocumentRef `json:"documents,omitempty"`
	Domain       *string       `json:"domain,omitempty"`
	Mode         *string       `json:"mode,omitempty"`
	Think        *bool         `json:"think,omitempty"`
	AllowAbstain *bool         `json:"allow_abstain,omitempty"`
}

// MarshalJSON serializes Question as []string when Questions is non-empty.
func (p SetParams) MarshalJSON() ([]byte, error) {
	type alias SetParams
	if len(p.Questions) > 0 {
		return json.Marshal(struct {
			Question []string `json:"question"`
			alias
		}{Question: p.Questions, alias: alias(p)})
	}
	return json.Marshal(alias(p))
}

// SpanParams are the parameters for a text span extraction.
// Note: /span always runs in fast mode. Sending mode="deep" or think=true is rejected (422).
// Set Question for a single question, or Questions for question-array batching
// (used with Decisions.SpanBatch).
type SpanParams struct {
	Question  string        `json:"question"`
	Questions []string      `json:"-"`
	State     string        `json:"state,omitempty"`
	Images    []ImageRef    `json:"images,omitempty"`
	Audio     []AudioRef    `json:"audio,omitempty"`
	Documents []DocumentRef `json:"documents,omitempty"`
	Domain    *string       `json:"domain,omitempty"`
	Mode      *string       `json:"mode,omitempty"`
	Think     *bool         `json:"think,omitempty"`
}

// MarshalJSON serializes Question as []string when Questions is non-empty.
func (p SpanParams) MarshalJSON() ([]byte, error) {
	type alias SpanParams
	if len(p.Questions) > 0 {
		return json.Marshal(struct {
			Question []string `json:"question"`
			alias
		}{Question: p.Questions, alias: alias(p)})
	}
	return json.Marshal(alias(p))
}

// GroundImageParams are the parameters for visual grounding via POST /ground.
type GroundImageParams struct {
	Question         string     `json:"question,omitempty"`
	Images           []ImageRef `json:"images,omitempty"`
	Video            *VideoRef  `json:"video,omitempty"`
	Domain           *string    `json:"domain,omitempty"`
	Mode             *string    `json:"mode,omitempty"`
	MinRegionPatches *int       `json:"min_region_patches,omitempty"`
	Kind             *string    `json:"kind,omitempty"`
	CoarseStep       *float64   `json:"coarse_step,omitempty"`
	FineResolution   *float64   `json:"fine_resolution,omitempty"`
	BoxesOnHits      *bool      `json:"boxes_on_hits,omitempty"`
	MaxProbes        *int       `json:"max_probes,omitempty"`
	AllowAbstain     *bool      `json:"allow_abstain,omitempty"`

	// Deprecated: Documents is not part of the v1.1.0 /ground schema.
	Documents []DocumentRef `json:"documents,omitempty"`
	// Deprecated: State is not part of the v1.1.0 /ground schema.
	State string `json:"state,omitempty"`
}

// GroundVideoParams are the parameters for video grounding via unified POST /ground.
type GroundVideoParams struct {
	Video    *VideoRef `json:"video,omitempty"`
	Question string    `json:"question,omitempty"`
	// Deprecated: Query is a legacy alias for Question; prefer Question.
	Query          string   `json:"-"`
	Domain         *string  `json:"domain,omitempty"`
	Kind           *string  `json:"kind,omitempty"`
	CoarseStep     *float64 `json:"coarse_step,omitempty"`
	FineResolution *float64 `json:"fine_resolution,omitempty"`
	BoxesOnHits    *bool    `json:"boxes_on_hits,omitempty"`
	MaxProbes      *int     `json:"max_probes,omitempty"`
	AllowAbstain   *bool    `json:"allow_abstain,omitempty"`
}

// AudioAttributeParams are the parameters for POST /audio/attribute.
// Attr must be one of "emotion", "condition", or "sound_event".
type AudioAttributeParams struct {
	Attr  string     `json:"attr"`
	Audio []AudioRef `json:"audio,omitempty"`
}

// BatchQuestion defines a single question within a batch request.
type BatchQuestion struct {
	Type         string `json:"type,omitempty"`
	Instructions string `json:"instructions,omitempty"`
	Question     string `json:"question,omitempty"`
	Criteria     any    `json:"criteria,omitempty"`
	Options      []any  `json:"options,omitempty"`
	Levels       []any  `json:"levels,omitempty"`
	Buckets      *int   `json:"buckets,omitempty"`
}

// BatchParams are the parameters for a batch (systemone) request.
type BatchParams struct {
	Model     string                   `json:"model,omitempty"`
	State     string                   `json:"state,omitempty"`
	Images    []ImageRef               `json:"images,omitempty"`
	Audio     []AudioRef               `json:"audio,omitempty"`
	Documents []DocumentRef            `json:"documents,omitempty"`
	Signals   []SignalRef              `json:"signals,omitempty"`
	Assets    map[string]any           `json:"assets,omitempty"`
	Questions map[string]BatchQuestion `json:"questions,omitempty"`
	Mode      *string                  `json:"mode,omitempty"`
}

// DataDecisionParams are the parameters for a data-science decision via POST /ds.
type DataDecisionParams struct {
	Question     string        `json:"question"`
	Signals      []SignalRef   `json:"signals,omitempty"`
	State        string        `json:"state,omitempty"`
	Images       []ImageRef    `json:"images,omitempty"`
	Audio        []AudioRef    `json:"audio,omitempty"`
	Documents    []DocumentRef `json:"documents,omitempty"`
	Options      []any         `json:"options,omitempty"`
	Kind         *string       `json:"kind,omitempty"`
	Domain       *string       `json:"domain,omitempty"`
	Mode         *string       `json:"mode,omitempty"`
	Think        *bool         `json:"think,omitempty"`
	AllowAbstain *bool         `json:"allow_abstain,omitempty"`
}

// ExtractParams are the parameters for exact field extraction from documents.
type ExtractParams struct {
	Question  string        `json:"question,omitempty"`
	Fields    []string      `json:"fields,omitempty"`
	State     string        `json:"state,omitempty"`
	Documents []DocumentRef `json:"documents,omitempty"`
}

// ── Response types ────────────────────────────────────────────────

// EvidenceSpan is a character range in the input text that supports the decision.
type EvidenceSpan struct {
	Start    int     `json:"start"`
	End      int     `json:"end"`
	Text     string  `json:"text"`
	Document *string `json:"document,omitempty"`
}

// Evidence contains evidence supporting the decision.
type Evidence struct {
	Spans []EvidenceSpan `json:"spans"`
}

// Verification is the result of the deep-mode verification step.
type Verification struct {
	Performed bool   `json:"performed"`
	Result    string `json:"result"`
}

// DocumentNote is per-document extraction status.
type DocumentNote struct {
	Document  string  `json:"document"`
	Status    string  `json:"status"`
	Chars     *int    `json:"chars,omitempty"`
	Tokens    *int    `json:"tokens,omitempty"`
	Truncated *bool   `json:"truncated,omitempty"`
	Reason    *string `json:"reason,omitempty"`
}

// CategoricalDecision is the response for boolean and choice endpoints.
type CategoricalDecision struct {
	Type            string             `json:"type"`
	Value           any                `json:"value"`
	Probability     *float64           `json:"probability,omitempty"`
	Distribution    map[string]float64 `json:"distribution,omitempty"`
	Status          string             `json:"status"`
	Abstain         *bool              `json:"abstain,omitempty"`
	AbstainReason   *string            `json:"abstain_reason,omitempty"`
	Mode            string             `json:"mode"`
	Policy          *string            `json:"policy,omitempty"`
	ThinkAllowed    *bool              `json:"think_allowed,omitempty"`
	Thought         bool               `json:"thought"`
	Verification    Verification       `json:"verification"`
	Evidence        Evidence           `json:"evidence"`
	LatencyMs       float64            `json:"latency_ms"`
	Model           string             `json:"model"`
	ReadAs          map[string]any     `json:"read_as,omitempty"`
	Command         *string            `json:"command,omitempty"`
	InputTokens     *int               `json:"input_tokens,omitempty"`
	ContextTokens   *int               `json:"context_tokens,omitempty"`
	ProcessedTokens *int               `json:"processed_tokens,omitempty"`
	ImageTokens     *int               `json:"image_tokens,omitempty"`
	DocumentTokens  *int               `json:"document_tokens,omitempty"`
	BillableTokens  *int               `json:"billable_tokens,omitempty"`
	DocumentNotes   []DocumentNote     `json:"document_notes,omitempty"`
}

// BooleanDecision is the response for the boolean endpoint (type alias for clarity).
type BooleanDecision = CategoricalDecision

// ChoiceDecision is the response for the choice endpoint.
type ChoiceDecision = CategoricalDecision

// DecideDecision is the response for the decide (auto-detect) endpoint.
// Because POST /decide may route to boolean, choice, score, set, span, or ground,
// DecideDecision preserves all union fields and provides typed unwrap helpers.
type DecideDecision struct {
	Type            string             `json:"type"`
	Value           any                `json:"value"`
	Probability     *float64           `json:"probability,omitempty"`
	Distribution    map[string]float64 `json:"distribution,omitempty"`
	Levels          map[string]float64 `json:"levels,omitempty"`
	Probabilities   map[string]float64 `json:"probabilities,omitempty"`
	Count           *int               `json:"count,omitempty"`
	Found           *bool              `json:"found,omitempty"`
	Grounded        *bool              `json:"grounded,omitempty"`
	Status          string             `json:"status"`
	Abstain         *bool              `json:"abstain,omitempty"`
	AbstainReason   *string            `json:"abstain_reason,omitempty"`
	Mode            string             `json:"mode"`
	Policy          *string            `json:"policy,omitempty"`
	ThinkAllowed    *bool              `json:"think_allowed,omitempty"`
	Thought         bool               `json:"thought"`
	Verification    Verification       `json:"verification"`
	Evidence        Evidence           `json:"evidence"`
	LatencyMs       float64            `json:"latency_ms"`
	Model           string             `json:"model"`
	ReadAs          map[string]any     `json:"read_as,omitempty"`
	Command         *string            `json:"command,omitempty"`
	InputTokens     *int               `json:"input_tokens,omitempty"`
	ContextTokens   *int               `json:"context_tokens,omitempty"`
	ProcessedTokens *int               `json:"processed_tokens,omitempty"`
	ImageTokens     *int               `json:"image_tokens,omitempty"`
	DocumentTokens  *int               `json:"document_tokens,omitempty"`
	BillableTokens  *int               `json:"billable_tokens,omitempty"`
	DocumentNotes   []DocumentNote     `json:"document_notes,omitempty"`
	// Raw holds the original JSON payload for decoding into a specific decision type.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes DecideDecision while retaining Raw for typed helpers.
func (d *DecideDecision) UnmarshalJSON(data []byte) error {
	type alias DecideDecision
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*d = DecideDecision(a)
	d.Raw = append(json.RawMessage(nil), data...)
	return nil
}

// AsCategorical decodes the underlying payload into a CategoricalDecision.
func (d *DecideDecision) AsCategorical() (*CategoricalDecision, error) {
	if d == nil {
		return nil, errors.New("bivia: nil DecideDecision")
	}
	if d.Type != "boolean" && d.Type != "choice" && d.Type != "decide" {
		return nil, fmt.Errorf("bivia: cannot decode decision of type %q as CategoricalDecision", d.Type)
	}
	var out CategoricalDecision
	if err := json.Unmarshal(d.Raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AsScore decodes the underlying payload into a ScoreDecision.
func (d *DecideDecision) AsScore() (*ScoreDecision, error) {
	if d == nil {
		return nil, errors.New("bivia: nil DecideDecision")
	}
	if d.Type != "score" {
		return nil, fmt.Errorf("bivia: cannot decode decision of type %q as ScoreDecision", d.Type)
	}
	var out ScoreDecision
	if err := json.Unmarshal(d.Raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AsSet decodes the underlying payload into a SetDecision.
func (d *DecideDecision) AsSet() (*SetDecision, error) {
	if d == nil {
		return nil, errors.New("bivia: nil DecideDecision")
	}
	if d.Type != "set" {
		return nil, fmt.Errorf("bivia: cannot decode decision of type %q as SetDecision", d.Type)
	}
	var out SetDecision
	if err := json.Unmarshal(d.Raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AsSpan decodes the underlying payload into a SpanDecision.
func (d *DecideDecision) AsSpan() (*SpanDecision, error) {
	if d == nil {
		return nil, errors.New("bivia: nil DecideDecision")
	}
	if d.Type != "span" {
		return nil, fmt.Errorf("bivia: cannot decode decision of type %q as SpanDecision", d.Type)
	}
	var out SpanDecision
	if err := json.Unmarshal(d.Raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AsGround decodes the underlying payload into a GroundDecision.
func (d *DecideDecision) AsGround() (*GroundDecision, error) {
	if d == nil {
		return nil, errors.New("bivia: nil DecideDecision")
	}
	if d.Type != "ground" {
		return nil, fmt.Errorf("bivia: cannot decode decision of type %q as GroundDecision", d.Type)
	}
	var out GroundDecision
	if err := json.Unmarshal(d.Raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ScoreDecision is the response for the score endpoint.
type ScoreDecision struct {
	Type            string             `json:"type"`
	Value           *float64           `json:"value,omitempty"`
	Levels          map[string]float64 `json:"levels,omitempty"`
	Status          string             `json:"status"`
	Abstain         *bool              `json:"abstain,omitempty"`
	AbstainReason   *string            `json:"abstain_reason,omitempty"`
	Mode            string             `json:"mode"`
	Policy          *string            `json:"policy,omitempty"`
	ThinkAllowed    *bool              `json:"think_allowed,omitempty"`
	Thought         bool               `json:"thought"`
	Verification    Verification       `json:"verification"`
	Evidence        Evidence           `json:"evidence"`
	LatencyMs       float64            `json:"latency_ms"`
	Model           string             `json:"model"`
	InputTokens     *int               `json:"input_tokens,omitempty"`
	ContextTokens   *int               `json:"context_tokens,omitempty"`
	ProcessedTokens *int               `json:"processed_tokens,omitempty"`
	ImageTokens     *int               `json:"image_tokens,omitempty"`
	DocumentTokens  *int               `json:"document_tokens,omitempty"`
	BillableTokens  *int               `json:"billable_tokens,omitempty"`
	DocumentNotes   []DocumentNote     `json:"document_notes,omitempty"`
}

// SetDecision is the response for the set (multi-select) endpoint.
type SetDecision struct {
	Type            string             `json:"type"`
	Value           []any              `json:"value,omitempty"`
	Probabilities   map[string]float64 `json:"probabilities,omitempty"`
	Status          string             `json:"status"`
	Abstain         *bool              `json:"abstain,omitempty"`
	AbstainReason   *string            `json:"abstain_reason,omitempty"`
	Mode            string             `json:"mode"`
	Policy          *string            `json:"policy,omitempty"`
	ThinkAllowed    *bool              `json:"think_allowed,omitempty"`
	Thought         bool               `json:"thought"`
	Verification    Verification       `json:"verification"`
	Evidence        Evidence           `json:"evidence"`
	LatencyMs       float64            `json:"latency_ms"`
	Model           string             `json:"model"`
	InputTokens     *int               `json:"input_tokens,omitempty"`
	ContextTokens   *int               `json:"context_tokens,omitempty"`
	ProcessedTokens *int               `json:"processed_tokens,omitempty"`
	ImageTokens     *int               `json:"image_tokens,omitempty"`
	DocumentTokens  *int               `json:"document_tokens,omitempty"`
	BillableTokens  *int               `json:"billable_tokens,omitempty"`
	DocumentNotes   []DocumentNote     `json:"document_notes,omitempty"`
}

// SpanDecision is the response for the span endpoint.
type SpanDecision struct {
	Type            string         `json:"type"`
	Value           []EvidenceSpan `json:"value,omitempty"`
	Status          string         `json:"status"`
	Abstain         *bool          `json:"abstain,omitempty"`
	AbstainReason   *string        `json:"abstain_reason,omitempty"`
	Mode            string         `json:"mode"`
	Policy          *string        `json:"policy,omitempty"`
	ThinkAllowed    *bool          `json:"think_allowed,omitempty"`
	Thought         bool           `json:"thought"`
	Verification    Verification   `json:"verification"`
	Evidence        Evidence       `json:"evidence"`
	LatencyMs       float64        `json:"latency_ms"`
	Model           string         `json:"model"`
	InputTokens     *int           `json:"input_tokens,omitempty"`
	ContextTokens   *int           `json:"context_tokens,omitempty"`
	ProcessedTokens *int           `json:"processed_tokens,omitempty"`
	ImageTokens     *int           `json:"image_tokens,omitempty"`
	DocumentTokens  *int           `json:"document_tokens,omitempty"`
	BillableTokens  *int           `json:"billable_tokens,omitempty"`
	DocumentNotes   []DocumentNote `json:"document_notes,omitempty"`
}

// QuestionBatchResponse is the response when question is passed as an array of strings
// to /decide, /boolean, /choice, /score, /set, or /span.
// Each element of Results is raw JSON for the corresponding decision envelope.
type QuestionBatchResponse struct {
	Model   string            `json:"model"`
	Count   int               `json:"count"`
	Results []json.RawMessage `json:"results"`
	Usage   Usage             `json:"usage"`
}

// GroundRegion is a detected region in an image.
type GroundRegion struct {
	Label string    `json:"label"`
	Box   []float64 `json:"box"`
	Score *float64  `json:"score,omitempty"`
}

// GroundDecision is the response for the ground (image grounding) endpoint.
// Unlike other decision types, this does not include the full decision envelope.
type GroundDecision struct {
	Type            string         `json:"type"`
	Value           []GroundRegion `json:"value"`
	Count           int            `json:"count"`
	Found           bool           `json:"found"`
	Grounded        bool           `json:"grounded"`
	ReadAs          map[string]any `json:"read_as,omitempty"`
	InputTokens     *int           `json:"input_tokens,omitempty"`
	ContextTokens   *int           `json:"context_tokens,omitempty"`
	ProcessedTokens *int           `json:"processed_tokens,omitempty"`
	ImageTokens     *int           `json:"image_tokens,omitempty"`
	BillableTokens  *int           `json:"billable_tokens,omitempty"`
}

// AudioAttributeDecision is the response for POST /audio/attribute.
type AudioAttributeDecision struct {
	Type           string             `json:"type"`
	Attribute      string             `json:"attribute"`
	Value          *string            `json:"value"`
	Label          *string            `json:"label"`
	Scores         map[string]float64 `json:"scores"`
	Status         string             `json:"status"`
	Abstain        *bool              `json:"abstain,omitempty"`
	AbstainReason  *string            `json:"abstain_reason,omitempty"`
	InputTokens    *int               `json:"input_tokens,omitempty"`
	ImageTokens    *int               `json:"image_tokens,omitempty"`
	BillableTokens *int               `json:"billable_tokens,omitempty"`
}

// ExtractValue is a single extracted field value with its source offset.
type ExtractValue struct {
	Type       string   `json:"type,omitempty"`
	Field      string   `json:"field,omitempty"`
	Value      *string  `json:"value"`
	Start      *int     `json:"start,omitempty"`
	End        *int     `json:"end,omitempty"`
	Confidence *float64 `json:"confidence,omitempty"`
	Found      bool     `json:"found"`
	Grounded   bool     `json:"grounded"`
	Truncated  *bool    `json:"truncated,omitempty"`
	Anchored   *bool    `json:"anchored,omitempty"`
	Document   *string  `json:"document,omitempty"`
}

// ExtractDecision is the response for POST /extract.
// Single-field requests (params.Question) return flat ExtractResult fields
// (Field, Value, Start, End, Confidence, Found, Truncated); multi-field requests
// (params.Fields) return Values keyed by field name.
type ExtractDecision struct {
	Type           string                  `json:"type"`
	Field          string                  `json:"field,omitempty"`
	Value          *string                 `json:"value,omitempty"`
	Start          *int                    `json:"start,omitempty"`
	End            *int                    `json:"end,omitempty"`
	Confidence     *float64                `json:"confidence,omitempty"`
	Found          *bool                   `json:"found,omitempty"`
	Grounded       bool                    `json:"grounded"`
	Truncated      *bool                   `json:"truncated,omitempty"`
	Anchored       *bool                   `json:"anchored,omitempty"`
	Document       *string                 `json:"document,omitempty"`
	Values         map[string]ExtractValue `json:"values,omitempty"`
	InputTokens    *int                    `json:"input_tokens,omitempty"`
	ImageTokens    *int                    `json:"image_tokens,omitempty"`
	DocumentTokens *int                    `json:"document_tokens,omitempty"`
	DocumentNotes  []DocumentNote          `json:"document_notes,omitempty"`
	BillableTokens *int                    `json:"billable_tokens,omitempty"`
}

// IsMultiField reports whether this ExtractDecision is a multi-field response.
func (e *ExtractDecision) IsMultiField() bool {
	return e != nil && e.Values != nil
}

// VideoHit is a temporal hit in a video scan.
type VideoHit struct {
	Start      *float64       `json:"start,omitempty"`
	End        *float64       `json:"end,omitempty"`
	PeakT      *float64       `json:"peak_t,omitempty"`
	OnsetT     *float64       `json:"onset_t,omitempty"`
	Confidence *float64       `json:"confidence,omitempty"`
	Boxes      []GroundRegion `json:"boxes,omitempty"`
}

// VideoGroundDecision is the response for video grounding via POST /ground.
type VideoGroundDecision struct {
	Type           string         `json:"type"`
	Kind           string         `json:"kind"`
	DurationS      float64        `json:"duration_s"`
	Scanned        *int           `json:"scanned,omitempty"`
	Truncated      *bool          `json:"truncated,omitempty"`
	Hits           []VideoHit     `json:"hits"`
	Audio          map[string]any `json:"audio,omitempty"`
	InputTokens    *int           `json:"input_tokens,omitempty"`
	ImageTokens    *int           `json:"image_tokens,omitempty"`
	BillableTokens *int           `json:"billable_tokens,omitempty"`
}

// ── Data-science (/ds) response types ─────────────────────────────

// InsightItem is a single ranked finding returned in InsightsDecision.
type InsightItem struct {
	Category   string  `json:"category"`
	Finding    string  `json:"finding"`
	Confidence float64 `json:"confidence"`
	Evidence   string  `json:"evidence"`
	Signal     *string `json:"signal,omitempty"`
}

// InsightsDecision is returned by POST /ds with kind="insights".
type InsightsDecision struct {
	Type           string        `json:"type"`
	Value          []string      `json:"value"`
	Insights       []InsightItem `json:"insights"`
	Summary        string        `json:"summary"`
	Status         string        `json:"status"`
	Abstain        *bool         `json:"abstain,omitempty"`
	AbstainReason  *string       `json:"abstain_reason,omitempty"`
	InputTokens    *int          `json:"input_tokens,omitempty"`
	ImageTokens    *int          `json:"image_tokens,omitempty"`
	BillableTokens *int          `json:"billable_tokens,omitempty"`
}

// LocalizationPoint is a sample index and optional timestamp in seconds.
type LocalizationPoint struct {
	Index   int      `json:"index"`
	Seconds *float64 `json:"seconds,omitempty"`
}

// LocalizationSpan is a start/end range of LocalizationPoints.
type LocalizationSpan struct {
	Start LocalizationPoint `json:"start"`
	End   LocalizationPoint `json:"end"`
}

// LocalizationEvent is a localized event in a signal returned in LocalizationDecision.
type LocalizationEvent struct {
	Signal     string            `json:"signal"`
	Kind       string            `json:"kind"`
	At         LocalizationPoint `json:"at"`
	Span       *LocalizationSpan `json:"span,omitempty"`
	Detail     string            `json:"detail"`
	Confidence float64           `json:"confidence"`
}

// LocalizationDecision is returned by POST /ds with kind="when".
type LocalizationDecision struct {
	Type           string              `json:"type"`
	Value          []LocalizationEvent `json:"value"`
	Summary        string              `json:"summary"`
	Status         string              `json:"status"`
	Abstain        *bool               `json:"abstain,omitempty"`
	AbstainReason  *string             `json:"abstain_reason,omitempty"`
	InputTokens    *int                `json:"input_tokens,omitempty"`
	ImageTokens    *int                `json:"image_tokens,omitempty"`
	BillableTokens *int                `json:"billable_tokens,omitempty"`
}

// DataDecision is the union response for POST /ds.
// Depending on params.Kind (or server auto-inference), the response may be a
// SetDecision, CategoricalDecision, InsightsDecision, or LocalizationDecision.
// Use AsSet, AsCategorical, AsInsights, or AsLocalization to decode into the
// strongly typed variant, or inspect fields directly.
type DataDecision struct {
	Type            string             `json:"type"`
	Value           any                `json:"value"`
	Probability     *float64           `json:"probability,omitempty"`
	Distribution    map[string]float64 `json:"distribution,omitempty"`
	Probabilities   map[string]float64 `json:"probabilities,omitempty"`
	Insights        []InsightItem      `json:"insights,omitempty"`
	Summary         *string            `json:"summary,omitempty"`
	Status          string             `json:"status"`
	Abstain         *bool              `json:"abstain,omitempty"`
	AbstainReason   *string            `json:"abstain_reason,omitempty"`
	Mode            string             `json:"mode,omitempty"`
	Policy          *string            `json:"policy,omitempty"`
	ThinkAllowed    *bool              `json:"think_allowed,omitempty"`
	Thought         bool               `json:"thought,omitempty"`
	Verification    Verification       `json:"verification"`
	Evidence        Evidence           `json:"evidence"`
	LatencyMs       float64            `json:"latency_ms,omitempty"`
	Model           string             `json:"model,omitempty"`
	InputTokens     *int               `json:"input_tokens,omitempty"`
	ContextTokens   *int               `json:"context_tokens,omitempty"`
	ProcessedTokens *int               `json:"processed_tokens,omitempty"`
	ImageTokens     *int               `json:"image_tokens,omitempty"`
	DocumentTokens  *int               `json:"document_tokens,omitempty"`
	BillableTokens  *int               `json:"billable_tokens,omitempty"`
	DocumentNotes   []DocumentNote     `json:"document_notes,omitempty"`
	// Raw holds the original JSON payload for decoding into a specific decision type.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes DataDecision while retaining Raw for typed helpers.
func (d *DataDecision) UnmarshalJSON(data []byte) error {
	type alias DataDecision
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*d = DataDecision(a)
	d.Raw = append(json.RawMessage(nil), data...)
	return nil
}

// AsCategorical decodes the underlying payload into a CategoricalDecision.
func (d *DataDecision) AsCategorical() (*CategoricalDecision, error) {
	if d == nil {
		return nil, errors.New("bivia: nil DataDecision")
	}
	if d.Type != "boolean" && d.Type != "choice" && d.Type != "decide" {
		return nil, fmt.Errorf("bivia: cannot decode data decision of type %q as CategoricalDecision", d.Type)
	}
	var out CategoricalDecision
	if err := json.Unmarshal(d.Raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AsSet decodes the underlying payload into a SetDecision.
func (d *DataDecision) AsSet() (*SetDecision, error) {
	if d == nil {
		return nil, errors.New("bivia: nil DataDecision")
	}
	if d.Type != "set" {
		return nil, fmt.Errorf("bivia: cannot decode data decision of type %q as SetDecision", d.Type)
	}
	var out SetDecision
	if err := json.Unmarshal(d.Raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AsInsights decodes the underlying payload into an InsightsDecision.
func (d *DataDecision) AsInsights() (*InsightsDecision, error) {
	if d == nil {
		return nil, errors.New("bivia: nil DataDecision")
	}
	if d.Type != "insights" {
		return nil, fmt.Errorf("bivia: cannot decode data decision of type %q as InsightsDecision", d.Type)
	}
	var out InsightsDecision
	if err := json.Unmarshal(d.Raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AsLocalization decodes the underlying payload into a LocalizationDecision.
func (d *DataDecision) AsLocalization() (*LocalizationDecision, error) {
	if d == nil {
		return nil, errors.New("bivia: nil DataDecision")
	}
	if d.Type != "localization" {
		return nil, fmt.Errorf("bivia: cannot decode data decision of type %q as LocalizationDecision", d.Type)
	}
	var out LocalizationDecision
	if err := json.Unmarshal(d.Raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ── Batch response types ──────────────────────────────────────────

// BatchChoiceAnswer is a choice answer within a batch response.
type BatchChoiceAnswer struct {
	Type          string             `json:"type"`
	Choice        any                `json:"choice,omitempty"`
	Confidence    *float64           `json:"confidence,omitempty"`
	Probabilities map[string]float64 `json:"probabilities,omitempty"`
	Abstain       bool               `json:"abstain"`
	AbstainReason *string            `json:"abstain_reason,omitempty"`
	Abstained     bool               `json:"abstained"`
}

// BatchBooleanAnswer is a boolean answer within a batch response.
type BatchBooleanAnswer struct {
	Type          string   `json:"type"`
	Noul          *float64 `json:"noul,omitempty"`
	Probability   *float64 `json:"probability,omitempty"`
	Confidence    *float64 `json:"confidence,omitempty"`
	Abstain       bool     `json:"abstain"`
	AbstainReason *string  `json:"abstain_reason,omitempty"`
	Abstained     bool     `json:"abstained"`
}

// BatchScoreAnswer is a score answer within a batch response.
type BatchScoreAnswer struct {
	Type          string             `json:"type"`
	Score         *float64           `json:"score,omitempty"`
	Confidence    *float64           `json:"confidence,omitempty"`
	Legend        map[string]string  `json:"legend,omitempty"`
	Probabilities map[string]float64 `json:"probabilities,omitempty"`
	Distribution  map[string]float64 `json:"distribution,omitempty"`
	Abstain       bool               `json:"abstain"`
	AbstainReason *string            `json:"abstain_reason,omitempty"`
	Abstained     bool               `json:"abstained"`
}

// BatchSetAnswer is a set (multi-select) answer within a batch response.
// Selected may be nil when abstained.
type BatchSetAnswer struct {
	Type          string             `json:"type"`
	Selected      []any              `json:"selected,omitempty"`
	Probabilities map[string]float64 `json:"probabilities,omitempty"`
	Abstain       bool               `json:"abstain"`
	AbstainReason *string            `json:"abstain_reason,omitempty"`
	Abstained     bool               `json:"abstained"`
}

// BatchBoxAnswer is a bounding-box answer within a batch response.
type BatchBoxAnswer struct {
	Type          string             `json:"type"`
	Box           map[string]float64 `json:"box,omitempty"`
	Label         *string            `json:"label,omitempty"`
	Confidence    *float64           `json:"confidence,omitempty"`
	Abstain       bool               `json:"abstain"`
	AbstainReason *string            `json:"abstain_reason,omitempty"`
	Abstained     bool               `json:"abstained"`
}

// Usage contains token usage for a batch or question-batch request.
type Usage struct {
	Questions       int  `json:"questions"`
	ContextTokens   *int `json:"context_tokens,omitempty"`
	InputTokens     int  `json:"input_tokens"`
	ProcessedTokens *int `json:"processed_tokens,omitempty"`
	OutputTokens    *int `json:"output_tokens,omitempty"`
	BillableTokens  int  `json:"billable_tokens"`
}

// BatchResponse is the response for the batch (systemone) endpoint.
// Answers is a map of question name to raw JSON; use json.Unmarshal to
// decode individual answers into the appropriate BatchXxxAnswer type.
type BatchResponse struct {
	Model        string                     `json:"model"`
	ModelVersion *string                    `json:"model_version,omitempty"`
	Answers      map[string]json.RawMessage `json:"answers"`
	Usage        Usage                      `json:"usage"`
}

// ── Model discovery & service health ──────────────────────────────

// ModelInfo describes a single available model.
type ModelInfo struct {
	Name        string   `json:"name"`
	Version     *string  `json:"version,omitempty"`
	Aliases     []string `json:"aliases,omitempty"`
	Description *string  `json:"description,omitempty"`
	ReleaseDate *string  `json:"release_date,omitempty"`
}

// ModelList is the response for the list models endpoint.
type ModelList struct {
	Models []ModelInfo `json:"models"`
}

// ModalityInfo contains feature flags for a modality.
type ModalityInfo struct {
	Available          *bool `json:"available,omitempty"`
	GroundingAvailable *bool `json:"grounding_available,omitempty"`
}

// Capabilities is the response for the capabilities endpoint.
type Capabilities struct {
	Model         *string        `json:"model,omitempty"`
	DecisionTypes []string       `json:"decision_types,omitempty"`
	Modalities    map[string]any `json:"modalities,omitempty"`
	Evidence      map[string]any `json:"evidence,omitempty"`
	Abstention    *bool          `json:"abstention,omitempty"`
	Extraction    map[string]any `json:"extraction,omitempty"`
	OpenAPI       *string        `json:"openapi,omitempty"`
}

// Health is the response for GET /health.
type Health struct {
	Status       string         `json:"status"`
	Ready        bool           `json:"ready"`
	Model        string         `json:"model"`
	Capabilities map[string]any `json:"capabilities,omitempty"`
}

// Readiness is the response for GET /ready.
type Readiness struct {
	Ready bool `json:"ready"`
}
