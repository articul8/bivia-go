package bivia

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newTestServerClient(t *testing.T, handler http.HandlerFunc, opts ...Option) (*Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	allOpts := append([]Option{
		WithAPIKey("test-key"),
		WithBaseURL(srv.URL + "/"), // intentionally include trailing slash to verify trimming
		WithMaxRetries(0),
	}, opts...)
	return NewClient(allOpts...), srv
}

func TestVersionAndClientAppHeader(t *testing.T) {
	if Version != "1.1.0" {
		t.Fatalf("expected Version 1.1.0, got %q", Version)
	}
	var gotHeader, gotPath string
	c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("X-A8-Client-App")
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ready":true}`))
	})
	res, err := c.Service.Ready(context.Background())
	if err != nil {
		t.Fatalf("Ready: %v", err)
	}
	if !res.Ready {
		t.Fatal("expected ready=true")
	}
	if gotHeader != "bivia-go/1.1.0" {
		t.Fatalf("expected X-A8-Client-App bivia-go/1.1.0, got %q", gotHeader)
	}
	if gotPath != "/ready" {
		t.Fatalf("expected trimmed path /ready, got %q", gotPath)
	}
}

func TestServiceHealthAndReady(t *testing.T) {
	c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/health":
			_, _ = w.Write([]byte(`{"status":"ok","ready":true,"model":"dec-1","capabilities":{"abstention":true}}`))
		case "/ready":
			_, _ = w.Write([]byte(`{"ready":true}`))
		default:
			http.NotFound(w, r)
		}
	})

	h, err := c.Service.Health(context.Background())
	if err != nil {
		t.Fatalf("Health: %v", err)
	}
	if h.Status != "ok" || !h.Ready || h.Model != "dec-1" || h.Capabilities["abstention"] != true {
		t.Fatalf("unexpected health: %+v", h)
	}

	rdy, err := c.Service.Ready(context.Background())
	if err != nil {
		t.Fatalf("Ready: %v", err)
	}
	if !rdy.Ready {
		t.Fatalf("expected ready=true")
	}
}

func TestAudioAttributeJSONAndMultipart(t *testing.T) {
	var gotPath, gotCT string
	var gotJSON map[string]any
	c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotCT = r.Header.Get("Content-Type")
		if strings.HasPrefix(gotCT, "multipart/form-data") {
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Errorf("ParseMultipartForm: %v", err)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			_ = json.Unmarshal([]byte(r.FormValue("json")), &gotJSON)
			if _, _, err := r.FormFile("audio"); err != nil {
				t.Errorf("missing audio file part: %v", err)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		} else {
			_ = json.NewDecoder(r.Body).Decode(&gotJSON)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"type":"attribute","attribute":"emotion","value":"angry","label":"angry",
			"scores":{"angry":0.87,"neutral":0.13},"status":"answered","abstain":false,
			"input_tokens":120,"image_tokens":0,"billable_tokens":1000
		}`))
	})

	res, err := c.Audio.Attribute(context.Background(), &AudioAttributeParams{
		Attr:  "emotion",
		Audio: []AudioRef{{B64: "UklGRg=="}},
	})
	if err != nil {
		t.Fatalf("Audio.Attribute JSON: %v", err)
	}
	if gotPath != "/audio/attribute" {
		t.Fatalf("expected /audio/attribute, got %s", gotPath)
	}
	if res.Type != "attribute" || res.Attribute != "emotion" || res.Value == nil || *res.Value != "angry" || res.Scores["angry"] != 0.87 {
		t.Fatalf("unexpected AudioAttributeDecision: %+v", res)
	}

	// Multipart
	gotJSON = nil
	res2, err := c.Audio.Attribute(context.Background(), &AudioAttributeParams{
		Attr: "sound_event",
	}, WithFile("audio", "clip.wav", strings.NewReader("RIFFDATA")))
	if err != nil {
		t.Fatalf("Audio.Attribute multipart: %v", err)
	}
	if !strings.HasPrefix(gotCT, "multipart/form-data") {
		t.Fatalf("expected multipart content-type, got %s", gotCT)
	}
	if _, hasAudio := gotJSON["audio"]; hasAudio {
		t.Fatalf("expected audio omitted in JSON part for multipart, got %v", gotJSON)
	}
	if res2.Status != "answered" {
		t.Fatalf("unexpected status: %s", res2.Status)
	}
}

func TestGroundingVideoUnifiedAndImageParams(t *testing.T) {
	var gotPath string
	var gotBody map[string]any
	c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotBody = nil
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			_ = r.ParseMultipartForm(1 << 20)
			_ = json.Unmarshal([]byte(r.FormValue("json")), &gotBody)
		} else {
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
		}
		w.Header().Set("Content-Type", "application/json")
		if _, isVideo := gotBody["kind"]; isVideo || strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			_, _ = w.Write([]byte(`{
				"type":"video_ground","kind":"event","duration_s":12.5,"scanned":25,"truncated":false,
				"hits":[{"onset_t":3.5,"confidence":0.91}],
				"audio":{"transcript":"alarm"},
				"input_tokens":500,"image_tokens":400,"billable_tokens":1000
			}`))
			return
		}
		_, _ = w.Write([]byte(`{
			"type":"ground","value":[{"label":"dent","box":[10,20,300,400],"score":0.92}],
			"count":1,"found":true,"grounded":true,
			"read_as":{"read_as":"ground"},"context_tokens":100,"processed_tokens":120,
			"input_tokens":120,"image_tokens":100,"billable_tokens":1000
		}`))
	})

	// Video multipart without Video struct: must POST /ground, send question, and omit "video":{}
	vres, err := c.Grounding.Video(context.Background(), &GroundVideoParams{
		Query: "tank alarm",
		Kind:  String("event"),
	}, WithFile("video", "tank.mp4", strings.NewReader("MP4BYTES")))
	if err != nil {
		t.Fatalf("Grounding.Video: %v", err)
	}
	if gotPath != "/ground" {
		t.Fatalf("expected unified /ground, got %s", gotPath)
	}
	if gotBody["question"] != "tank alarm" {
		t.Fatalf("expected question='tank alarm', got %v", gotBody["question"])
	}
	if _, hasVideo := gotBody["video"]; hasVideo {
		t.Fatalf("expected video omitted when nil, got %v", gotBody["video"])
	}
	if vres.Type != "video_ground" || len(vres.Hits) != 1 || *vres.Hits[0].OnsetT != 3.5 || vres.Audio["transcript"] != "alarm" {
		t.Fatalf("unexpected VideoGroundDecision: %+v", vres)
	}

	// Image grounding with v1.1.0 params
	ires, err := c.Grounding.Image(context.Background(), &GroundImageParams{
		Question:         "damage",
		Images:           []ImageRef{{URL: "https://example.com/car.jpg"}},
		Mode:             String("deep"),
		MinRegionPatches: Int(4),
		AllowAbstain:     Bool(false),
	})
	if err != nil {
		t.Fatalf("Grounding.Image: %v", err)
	}
	if gotBody["mode"] != "deep" || gotBody["min_region_patches"] != float64(4) || gotBody["allow_abstain"] != false {
		t.Fatalf("unexpected image ground request body: %v", gotBody)
	}
	if ires.Count != 1 || ires.ContextTokens == nil || *ires.ContextTokens != 100 || ires.ProcessedTokens == nil || *ires.ProcessedTokens != 120 || ires.ReadAs["read_as"] != "ground" {
		t.Fatalf("unexpected GroundDecision: %+v", ires)
	}
}

func TestExtractSingleAndMultiField(t *testing.T) {
	c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		if _, hasFields := req["fields"]; hasFields {
			_, _ = w.Write([]byte(`{
				"type":"extract","grounded":true,
				"values":{
					"deductible":{"type":"extract","field":"deductible","value":"$500","start":10,"end":14,"confidence":0.98,"found":true,"grounded":true,"truncated":false}
				},
				"input_tokens":80,"image_tokens":0,"document_tokens":60,"billable_tokens":1000
			}`))
			return
		}
		_, _ = w.Write([]byte(`{
			"type":"extract","field":"termination notice","value":"60 days","start":42,"end":49,
			"confidence":0.95,"found":true,"grounded":true,"truncated":false,
			"input_tokens":50,"image_tokens":0,"billable_tokens":1000
		}`))
	})

	single, err := c.Extract.Extract(context.Background(), &ExtractParams{
		Question: "termination notice",
		State:    "Either party may terminate with 60 days notice.",
	})
	if err != nil {
		t.Fatalf("Extract single: %v", err)
	}
	if single.IsMultiField() {
		t.Fatal("expected single-field response")
	}
	if single.Field != "termination notice" || single.Value == nil || *single.Value != "60 days" || single.Found == nil || !*single.Found || single.Start == nil || *single.Start != 42 || single.BillableTokens == nil || *single.BillableTokens != 1000 {
		t.Fatalf("unexpected single ExtractDecision: %+v", single)
	}

	multi, err := c.Extract.Extract(context.Background(), &ExtractParams{
		Fields: []string{"deductible"},
		State:  "Deductible is $500.",
	})
	if err != nil {
		t.Fatalf("Extract multi: %v", err)
	}
	if !multi.IsMultiField() {
		t.Fatal("expected multi-field response")
	}
	v := multi.Values["deductible"]
	if v.Value == nil || *v.Value != "$500" || !v.Found || !v.Grounded || multi.DocumentTokens == nil || *multi.DocumentTokens != 60 {
		t.Fatalf("unexpected multi ExtractDecision: %+v", multi)
	}
}

func TestDataDecideAllVariantsAndSignalShapes(t *testing.T) {
	var gotBody map[string]any
	c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotBody = nil
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			_ = r.ParseMultipartForm(1 << 20)
			_ = json.Unmarshal([]byte(r.FormValue("json")), &gotBody)
			if _, _, err := r.FormFile("signal"); err != nil {
				t.Errorf("missing signal file part: %v", err)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		} else {
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
		}
		w.Header().Set("Content-Type", "application/json")
		kind, _ := gotBody["kind"].(string)
		switch kind {
		case "insights":
			_, _ = w.Write([]byte(`{
				"type":"insights","value":["Upward trend"],"summary":"Strong upward trend.",
				"insights":[{"category":"trend","finding":"Upward trend","confidence":0.99,"evidence":"tau=+1.0","signal":"temp"}],
				"status":"answered","abstain":false,"input_tokens":10,"billable_tokens":1000
			}`))
		case "when":
			_, _ = w.Write([]byte(`{
				"type":"localization","summary":"Spike at sample 42.",
				"value":[{"signal":"vib","kind":"spike","at":{"index":42,"seconds":0.42},"span":{"start":{"index":40},"end":{"index":45}},"detail":"3.5 sigma spike","confidence":0.95}],
				"status":"answered","abstain":false
			}`))
		case "set":
			_, _ = w.Write([]byte(`{
				"type":"set","value":["drift"],"probabilities":{"drift":0.91,"spike":0.12},
				"status":"answered","mode":"fast","thought":false,"verification":{"performed":false,"result":"none"},"evidence":{"spans":[]},"latency_ms":12.3,"model":"dec-1"
			}`))
		default:
			_, _ = w.Write([]byte(`{
				"type":"choice","value":"normal","probability":0.88,"distribution":{"normal":0.88,"fault":0.12},
				"status":"answered","mode":"fast","thought":false,"verification":{"performed":false,"result":"none"},"evidence":{"spans":[]},"latency_ms":10.0,"model":"dec-1"
			}`))
		}
	})

	// 1-D float64 signal + Audio + insights
	dIns, err := c.Data.Decide(context.Background(), &DataDecisionParams{
		Question: "What happened?",
		Kind:     String("insights"),
		Signals:  []SignalRef{{Name: "temp", Data: []float64{1, 2, 3, 4}}},
		Audio:    []AudioRef{{URL: "https://example.com/a.wav"}},
	})
	if err != nil {
		t.Fatalf("Data.Decide insights: %v", err)
	}
	ins, err := dIns.AsInsights()
	if err != nil || ins.Type != "insights" || len(ins.Insights) != 1 || *ins.Insights[0].Signal != "temp" {
		t.Fatalf("unexpected InsightsDecision: %+v err=%v", ins, err)
	}

	// Base64 signal + when (localization)
	dLoc, err := c.Data.Decide(context.Background(), &DataDecisionParams{
		Question: "When did it spike?",
		Kind:     String("when"),
		Signals:  []SignalRef{{Name: "vib", Data: "AAAA", Dtype: "float32", Fs: Float64(100)}},
	})
	if err != nil {
		t.Fatalf("Data.Decide when: %v", err)
	}
	loc, err := dLoc.AsLocalization()
	if err != nil || loc.Type != "localization" || len(loc.Value) != 1 || loc.Value[0].At.Index != 42 || loc.Value[0].Span == nil || loc.Value[0].Span.End.Index != 45 {
		t.Fatalf("unexpected LocalizationDecision: %+v err=%v", loc, err)
	}

	// Multipart signal upload (Data: nil) + set
	dSet, err := c.Data.Decide(context.Background(), &DataDecisionParams{
		Question: "Which anomalies?",
		Kind:     String("set"),
		Signals:  []SignalRef{{Name: "sensor"}},
	}, WithFile("signal", "sensor.csv", strings.NewReader("1.0,2.0,3.0\n")))
	if err != nil {
		t.Fatalf("Data.Decide multipart set: %v", err)
	}
	setRes, err := dSet.AsSet()
	if err != nil || setRes.Probabilities["drift"] != 0.91 {
		t.Fatalf("unexpected SetDecision: %+v err=%v", setRes, err)
	}

	// 2-D signal + choice
	dCat, err := c.Data.Decide(context.Background(), &DataDecisionParams{
		Question: "Status?",
		Kind:     String("choice"),
		Signals:  []SignalRef{{Name: "imu", Data: [][]float64{{1, 2}, {3, 4}}}},
	})
	if err != nil {
		t.Fatalf("Data.Decide choice: %v", err)
	}
	catRes, err := dCat.AsCategorical()
	if err != nil || catRes.Value != "normal" || *catRes.Probability != 0.88 {
		t.Fatalf("unexpected CategoricalDecision: %+v err=%v", catRes, err)
	}
}

func TestQuestionBatchAndDecideUnionAndSpanAudio(t *testing.T) {
	var lastPath string
	var lastBody map[string]any
	c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
		lastPath = r.URL.Path
		lastBody = nil
		_ = json.NewDecoder(r.Body).Decode(&lastBody)
		w.Header().Set("Content-Type", "application/json")

		if _, isArr := lastBody["question"].([]any); isArr {
			_, _ = w.Write([]byte(`{
				"model":"dec-1","count":2,
				"results":[
					{"type":"boolean","value":"yes","probability":0.9,"status":"answered","abstain":false,"policy":"fast-1","mode":"fast","thought":false,"verification":{"performed":false,"result":"none"},"evidence":{"spans":[{"start":0,"end":4,"text":"test","document":"doc1.pdf"}]},"latency_ms":5,"model":"dec-1","context_tokens":100,"processed_tokens":110},
					{"type":"boolean","value":"no","probability":0.8,"status":"answered","abstain":false,"policy":"fast-1","mode":"fast","thought":false,"verification":{"performed":false,"result":"none"},"evidence":{"spans":[]},"latency_ms":4,"model":"dec-1"}
				],
				"usage":{"questions":2,"context_tokens":100,"input_tokens":120,"processed_tokens":220,"output_tokens":0,"billable_tokens":1000}
			}`))
			return
		}
		if r.URL.Path == "/decide" {
			_, _ = w.Write([]byte(`{
				"type":"score","value":7.5,"levels":{"7":0.4,"8":0.6},
				"status":"answered","abstain":false,"policy":"fast-1","mode":"fast","thought":false,
				"verification":{"performed":false,"result":"none"},"evidence":{"spans":[]},
				"latency_ms":11.2,"model":"dec-1","command":"rate risk","read_as":{"read_as":"score","range":[0,10]}
			}`))
			return
		}
		_, _ = w.Write([]byte(`{
			"type":"span","value":[{"start":0,"end":3,"text":"foo","document":"a.pdf"}],
			"status":"answered","abstain":false,"policy":"fast-1","mode":"fast","thought":false,
			"verification":{"performed":false,"result":"none"},"evidence":{"spans":[]},"latency_ms":3.1,"model":"dec-1"
		}`))
	})

	// Question-array batching on /boolean
	batch, err := c.Decisions.BooleanBatch(context.Background(), &BooleanParams{
		Questions: []string{"Q1?", "Q2?"},
		State:     "shared context",
	})
	if err != nil {
		t.Fatalf("BooleanBatch: %v", err)
	}
	if lastPath != "/boolean" || batch.Count != 2 || len(batch.Results) != 2 || batch.Usage.ContextTokens == nil || *batch.Usage.ContextTokens != 100 {
		t.Fatalf("unexpected QuestionBatchResponse: %+v", batch)
	}
	var first CategoricalDecision
	if err := json.Unmarshal(batch.Results[0], &first); err != nil {
		t.Fatalf("unmarshal batch item: %v", err)
	}
	if first.Policy == nil || *first.Policy != "fast-1" || first.Abstain == nil || *first.Abstain != false || len(first.Evidence.Spans) != 1 || *first.Evidence.Spans[0].Document != "doc1.pdf" {
		t.Fatalf("unexpected EnvelopeBase/EvidenceSpan fields: %+v", first)
	}

	// Decide with omitted Question (spoken command audio) returning ScoreDecision
	dec, err := c.Decisions.Create(context.Background(), &DecideParams{
		Audio: []AudioRef{{B64: "UklGRg=="}},
	})
	if err != nil {
		t.Fatalf("Decisions.Create: %v", err)
	}
	if _, hasQ := lastBody["question"]; hasQ {
		t.Fatalf("expected empty Question omitted in DecideParams, got %v", lastBody)
	}
	if dec.Levels["8"] != 0.6 || dec.Command == nil || *dec.Command != "rate risk" || dec.ReadAs["read_as"] != "score" {
		t.Fatalf("unexpected DecideDecision: %+v", dec)
	}
	scoreDec, err := dec.AsScore()
	if err != nil || scoreDec.Value == nil || *scoreDec.Value != 7.5 {
		t.Fatalf("unexpected AsScore: %+v err=%v", scoreDec, err)
	}

	// Span with Audio
	sp, err := c.Decisions.Span(context.Background(), &SpanParams{
		Question: "Find foo",
		Audio:    []AudioRef{{URL: "https://example.com/a.wav"}},
	})
	if err != nil {
		t.Fatalf("Decisions.Span: %v", err)
	}
	if _, hasAudio := lastBody["audio"]; !hasAudio {
		t.Fatalf("expected audio in SpanParams, got %v", lastBody)
	}
	if len(sp.Value) != 1 || sp.Value[0].Document == nil || *sp.Value[0].Document != "a.pdf" {
		t.Fatalf("unexpected SpanDecision: %+v", sp)
	}
}

func TestBatchModelsAndCapabilities(t *testing.T) {
	c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/systemone":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["assets"] == nil {
				t.Errorf("expected assets in BatchParams")
				http.Error(w, "missing assets", http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(`{
				"model":"dec-1","model_version":"dec-1.1",
				"answers":{
					"s":{"type":"set","selected":null,"probabilities":{"a":0.2},"abstain":true,"abstain_reason":"low_conf","abstained":true}
				},
				"usage":{"questions":1,"context_tokens":50,"input_tokens":60,"processed_tokens":60,"billable_tokens":1000}
			}`))
		case "/v1/models":
			_, _ = w.Write([]byte(`{"models":[{"name":"dec-1","version":"1.1.0","aliases":["latest"],"description":"Bivia","release_date":"2026-01-01"}]}`))
		case "/capabilities":
			_, _ = w.Write([]byte(`{"model":"dec-1","extraction":{"enabled":true},"openapi":"/openapi.json"}`))
		}
	})

	br, err := c.Batch.Create(context.Background(), &BatchParams{
		Assets: map[string]any{"img1": map[string]any{"url": "https://example.com/1.jpg"}},
		Questions: map[string]BatchQuestion{
			"s": {Type: "set", Instructions: "Pick", Options: []any{"a"}},
		},
	})
	if err != nil {
		t.Fatalf("Batch.Create: %v", err)
	}
	if br.ModelVersion == nil || *br.ModelVersion != "dec-1.1" {
		t.Fatalf("expected model_version dec-1.1, got %v", br.ModelVersion)
	}
	var setAns BatchSetAnswer
	if err := json.Unmarshal(br.Answers["s"], &setAns); err != nil {
		t.Fatalf("unmarshal BatchSetAnswer: %v", err)
	}
	if !setAns.Abstain || setAns.AbstainReason == nil || *setAns.AbstainReason != "low_conf" || setAns.Selected != nil {
		t.Fatalf("unexpected BatchSetAnswer: %+v", setAns)
	}

	ml, err := c.Models.List(context.Background())
	if err != nil || len(ml.Models) != 1 || ml.Models[0].Version == nil || *ml.Models[0].Version != "1.1.0" || len(ml.Models[0].Aliases) != 1 {
		t.Fatalf("unexpected ModelList: %+v err=%v", ml, err)
	}

	capRes, err := c.Models.Capabilities(context.Background())
	if err != nil || capRes.Extraction["enabled"] != true || capRes.OpenAPI == nil || *capRes.OpenAPI != "/openapi.json" {
		t.Fatalf("unexpected Capabilities: %+v err=%v", capRes, err)
	}
}

func TestRetryAfterPreservesBodyAndCanceledContextNotRetried(t *testing.T) {
	var attempts int32
	c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&attempts, 1)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Retry-After", "0.01")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"message":"rate limit exceeded","code":"rate_limited"}`))
	}, WithMaxRetries(1))

	_, err := c.Service.Ready(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if atomic.LoadInt32(&attempts) != 2 {
		t.Fatalf("expected 2 attempts, got %d", attempts)
	}
	if apiErr.RetryAfter != "0.01" {
		t.Fatalf("expected RetryAfter '0.01', got %q", apiErr.RetryAfter)
	}
	if apiErr.Message != "rate limit exceeded" {
		t.Fatalf("expected Message from ErrorBody.message, got %q", apiErr.Message)
	}
	bodyMap, ok := apiErr.Body.(map[string]any)
	if !ok || bodyMap["code"] != "rate_limited" {
		t.Fatalf("expected Body preserved as JSON map, got %#v", apiErr.Body)
	}

	// Non-JSON error body
	c2, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = io.WriteString(w, "Bad Gateway Upstream")
	})
	_, err = c2.Service.Ready(context.Background())
	if !errors.As(err, &apiErr) || apiErr.Message != "Bad Gateway Upstream" || apiErr.Body != "Bad Gateway Upstream" {
		t.Fatalf("expected non-JSON body preserved, got %#v", apiErr)
	}

	// Canceled context must NOT retry
	var cancelAttempts int32
	c3, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&cancelAttempts, 1)
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}, WithMaxRetries(3))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = c3.Service.Ready(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if atomic.LoadInt32(&cancelAttempts) != 0 {
		t.Fatalf("expected 0 server calls for pre-canceled ctx, got %d", cancelAttempts)
	}

	// parseRetryAfter HTTP-date support & clamping
	future := time.Now().Add(2 * time.Second).UTC().Format(http.TimeFormat)
	if d, ok := parseRetryAfter(future); !ok || d <= 0 || d > 5*time.Second {
		t.Fatalf("expected valid HTTP-date duration, got %v ok=%v", d, ok)
	}
	if d, ok := parseRetryAfter("99999"); !ok || d != maxRetryAfterDelay {
		t.Fatalf("expected clamped maxRetryAfterDelay, got %v ok=%v", d, ok)
	}
	if d, ok := parseRetryAfter("1e15"); !ok || d != maxRetryAfterDelay {
		t.Fatalf("expected huge float clamped without int64 overflow, got %v ok=%v", d, ok)
	}
}

func TestPR6ReviewFixes(t *testing.T) {
	// 1. "detail": null / "" / [] falls through to "error" / "message"
	resp := &http.Response{StatusCode: http.StatusBadRequest, Header: http.Header{}}
	apiErr, _ := parseAPIError(resp, []byte(`{"detail":null,"message":"fallback msg"}`))
	if apiErr.Message != "fallback msg" {
		t.Fatalf("expected fallback msg, got %q", apiErr.Message)
	}
	apiErr2, _ := parseAPIError(resp, []byte(`{"detail":"","error":"fallback err"}`))
	if apiErr2.Message != "fallback err" {
		t.Fatalf("expected fallback err, got %q", apiErr2.Message)
	}
	apiErr3, _ := parseAPIError(resp, []byte(`{"detail":[],"message":"empty list fallback"}`))
	if apiErr3.Message != "empty list fallback" {
		t.Fatalf("expected empty list fallback, got %q", apiErr3.Message)
	}

	// 2. Nil receiver & type mismatch guards on DecideDecision.As* and DataDecision.As*
	var nilDecide *DecideDecision
	if _, err := nilDecide.AsScore(); err == nil {
		t.Fatal("expected error on nil DecideDecision.AsScore()")
	}
	var nilData *DataDecision
	if _, err := nilData.AsSet(); err == nil {
		t.Fatal("expected error on nil DataDecision.AsSet()")
	}
	var nilExtract *ExtractDecision
	if nilExtract.IsMultiField() {
		t.Fatal("expected false on nil ExtractDecision.IsMultiField()")
	}

	var insData DataDecision
	if err := json.Unmarshal([]byte(`{"type":"insights","value":["trend"],"summary":"s","status":"answered"}`), &insData); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, err := insData.AsSet(); err == nil {
		t.Fatal("expected type mismatch error calling DataDecision.AsSet() on insights")
	}
	if _, err := insData.AsInsights(); err != nil {
		t.Fatalf("expected AsInsights() to succeed, got %v", err)
	}

	var boolDecide DecideDecision
	if err := json.Unmarshal([]byte(`{"type":"boolean","value":"yes","status":"answered"}`), &boolDecide); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, err := boolDecide.AsScore(); err == nil {
		t.Fatal("expected type mismatch error calling DecideDecision.AsScore() on boolean")
	}
	if _, err := boolDecide.AsCategorical(); err != nil {
		t.Fatalf("expected AsCategorical() to succeed, got %v", err)
	}

	// 3. *Batch without Questions and single methods with Questions fail fast
	c := NewClient(WithAPIKey("test-key"), WithBaseURL("http://127.0.0.1:1"))
	if _, err := c.Decisions.BooleanBatch(context.Background(), &BooleanParams{Question: "single?"}); err == nil {
		t.Fatal("expected error calling BooleanBatch without Questions")
	}
	if _, err := c.Decisions.Boolean(context.Background(), &BooleanParams{Questions: []string{"Q1?", "Q2?"}}); err == nil {
		t.Fatal("expected error calling Boolean with Questions set")
	}
	if _, err := c.Decisions.ChoiceBatch(context.Background(), nil); err == nil {
		t.Fatal("expected error calling ChoiceBatch with nil params")
	}
	if _, err := c.Decisions.Create(context.Background(), &DecideParams{Questions: []string{"Q1?"}}); err == nil {
		t.Fatal("expected error calling Create with Questions set")
	}
	if _, err := c.Decisions.ScoreBatch(context.Background(), &ScoreParams{}); err == nil {
		t.Fatal("expected error calling ScoreBatch without Questions")
	}
	if _, err := c.Decisions.MultiSelect(context.Background(), &SetParams{Questions: []string{"Q1?"}}); err == nil {
		t.Fatal("expected error calling MultiSelect with Questions set")
	}
	if _, err := c.Decisions.SpanBatch(context.Background(), &SpanParams{}); err == nil {
		t.Fatal("expected error calling SpanBatch without Questions")
	}
}
