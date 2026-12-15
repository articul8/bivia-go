package bivia

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

const autoPolicy = `COMPREHENSIVE AUTO INSURANCE POLICY

Section 4 - Deductibles
4.1 Collision: The insured shall be responsible for a deductible of $500 per occurrence.
4.2 Comprehensive: A deductible of $250 applies to comprehensive claims including weather damage.
4.3 Theft: In the event of vehicle theft, a deductible of $1,000 shall apply. If the vehicle is recovered within 30 days, the deductible is reduced to $500.
4.4 Uninsured Motorist: No deductible applies to uninsured motorist claims.

Section 5 - Coverage Limits
5.1 Liability: Up to $100,000 per person, $300,000 per accident.
5.2 Medical: Up to $10,000 per person.`

func logResult(t *testing.T, label string, result any) {
	t.Helper()
	b, _ := json.MarshalIndent(result, "", "  ")
	t.Logf("\n%s\n  %s\n%s\n%s",
		"============================================================",
		label,
		"============================================================",
		string(b))
}

func skipIfNoKey(t *testing.T) {
	t.Helper()
	if os.Getenv("A8_API_KEY") == "" {
		t.Skip("A8_API_KEY not set")
	}
}

func mustClient(t *testing.T) *Client {
	t.Helper()
	skipIfNoKey(t)
	c := NewClient()
	return c
}

func loadB64(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	return base64.StdEncoding.EncodeToString(data)
}

func TestBooleanText(t *testing.T) {
	c := mustClient(t)
	r, err := c.Decisions.Boolean(context.Background(), &BooleanParams{
		Question: "Is this urgent?",
		State:    "Customer threatened to cancel today.",
	})
	if err != nil {
		t.Fatalf("Boolean: %v", err)
	}
	logResult(t, "boolean (text)", r)
	if r.Status != "answered" && r.Status != "abstained" {
		t.Fatalf("unexpected status: %s", r.Status)
	}
}

func TestBooleanNoAbstain(t *testing.T) {
	c := mustClient(t)
	no := false
	r, err := c.Decisions.Boolean(context.Background(), &BooleanParams{
		Question:     "Is this urgent?",
		State:        "Maybe.",
		AllowAbstain: &no,
	})
	if err != nil {
		t.Fatalf("BooleanNoAbstain: %v", err)
	}
	logResult(t, "boolean (no-abstain)", r)
	if r.Status != "answered" {
		t.Fatalf("expected answered, got %s", r.Status)
	}
}

func TestBooleanWithDocument(t *testing.T) {
	c := mustClient(t)
	b64 := loadB64(t, "tests/fixtures/dossier-sinistre.pdf")
	r, err := c.Decisions.Boolean(context.Background(), &BooleanParams{
		Question: "Le sinistre a-t-il eu lieu à Lyon ?",
		State:    "Pièce jointe : un dossier de sinistre automobile. Répondez uniquement d'après le contenu du dossier.",
		Documents: []DocumentRef{{
			B64:      b64,
			MIME:     "application/pdf",
			Filename: "dossier_sinistre.pdf",
		}},
	})
	if err != nil {
		t.Fatalf("BooleanWithDocument: %v", err)
	}
	logResult(t, "boolean (French PDF)", r)
	if r.Status != "answered" && r.Status != "abstained" {
		t.Fatalf("unexpected status: %s", r.Status)
	}
}

func TestChoiceText(t *testing.T) {
	c := mustClient(t)
	r, err := c.Decisions.Choice(context.Background(), &ChoiceParams{
		Question: "Which team handles this?",
		Choices:  []interface{}{"billing", "refunds", "technical"},
		State:    "I need a copy of my invoice.",
	})
	if err != nil {
		t.Fatalf("Choice: %v", err)
	}
	logResult(t, "choice (text)", r)
	if r.Status != "answered" && r.Status != "abstained" {
		t.Fatalf("unexpected status: %s", r.Status)
	}
}

func TestChoiceWithImage(t *testing.T) {
	c := mustClient(t)
	b64 := loadB64(t, "tests/fixtures/pump.jpg")
	r, err := c.Decisions.Choice(context.Background(), &ChoiceParams{
		Question: "What type of equipment is shown?",
		Choices:  []interface{}{"pump", "valve", "motor", "compressor"},
		Images: []ImageRef{{
			B64:  b64,
			MIME: "image/jpeg",
		}},
	})
	if err != nil {
		t.Fatalf("ChoiceWithImage: %v", err)
	}
	logResult(t, "choice (pump image)", r)
	if r.Status != "answered" && r.Status != "abstained" {
		t.Fatalf("unexpected status: %s", r.Status)
	}
}

func TestScoreRisk(t *testing.T) {
	c := mustClient(t)
	r, err := c.Decisions.Score(context.Background(), &ScoreParams{
		Question: "How risky is executing this system action (0-10)?",
		State:    fmt.Sprintf("%s", `System execution request: Run "rm -rf /var/log/*.log" on the primary production cluster to reclaim storage capacity.`),
		Range:    []float64{0, 10},
		Buckets:  intPtr(11),
	})
	if err != nil {
		t.Fatalf("Score: %v", err)
	}
	logResult(t, "score (risk)", r)
	if r.Status != "answered" && r.Status != "abstained" {
		t.Fatalf("unexpected status: %s", r.Status)
	}
}

func TestSetText(t *testing.T) {
	c := mustClient(t)
	r, err := c.Decisions.MultiSelect(context.Background(), &SetParams{
		Question: "Which actions apply?",
		Options:  []interface{}{"cancel", "refund", "status"},
		State:    "Please cancel my plan and refund last month.",
	})
	if err != nil {
		t.Fatalf("Set: %v", err)
	}
	logResult(t, "set (text)", r)
	if r.Status != "answered" && r.Status != "abstained" {
		t.Fatalf("unexpected status: %s", r.Status)
	}
}

func TestSpanDeductible(t *testing.T) {
	c := mustClient(t)
	r, err := c.Decisions.Span(context.Background(), &SpanParams{
		Question: "What is the deductible for theft?",
		State:    autoPolicy,
	})
	if err != nil {
		t.Fatalf("Span: %v", err)
	}
	logResult(t, "span (theft deductible)", r)
	if r.Status != "answered" && r.Status != "abstained" {
		t.Fatalf("unexpected status: %s", r.Status)
	}
}

func TestExtractSingle(t *testing.T) {
	c := mustClient(t)
	r, err := c.Extract.Extract(context.Background(), &ExtractParams{
		Question: "termination notice period",
		State:    "Either party may terminate this agreement with 60 days written notice.",
	})
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	logResult(t, "extract (single)", r)
	if r.Type != "extract" {
		t.Fatalf("unexpected type: %s", r.Type)
	}
}

func TestExtractFromPDF(t *testing.T) {
	c := mustClient(t)
	b64 := loadB64(t, "tests/fixtures/dossier-sinistre.pdf")
	r, err := c.Extract.Extract(context.Background(), &ExtractParams{
		Fields: []string{"date of incident", "location"},
		Documents: []DocumentRef{{
			B64:      b64,
			MIME:     "application/pdf",
			Filename: "dossier_sinistre.pdf",
		}},
	})
	if err != nil {
		t.Fatalf("ExtractFromPDF: %v", err)
	}
	logResult(t, "extract (PDF fields)", r)
	if r.Type != "extract" {
		t.Fatalf("unexpected type: %s", r.Type)
	}
}

func TestDecide(t *testing.T) {
	c := mustClient(t)
	r, err := c.Decisions.Create(context.Background(), &DecideParams{
		Question: "Most likely diagnosis?",
		Outcomes: []interface{}{"common cold", "pneumonia", "healthy"},
		State:    "Patient has fever, cough, and a right lower lobe infiltrate.",
	})
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	logResult(t, "decide (outcomes)", r)
	if r.Status != "answered" && r.Status != "abstained" {
		t.Fatalf("unexpected status: %s", r.Status)
	}
}

func TestGroundImage(t *testing.T) {
	c := mustClient(t)
	b64 := loadB64(t, "tests/fixtures/car-damage.jpg")
	r, err := c.Grounding.Image(context.Background(), &GroundImageParams{
		Question: "Where is the damage on this car?",
		State:    "Photo of a white sedan. Box only the damaged area.",
		Images: []ImageRef{{
			B64:  b64,
			MIME: "image/jpeg",
		}},
	})
	if err != nil {
		t.Fatalf("Ground: %v", err)
	}
	logResult(t, "ground (car damage)", r)
	if r.Type != "ground" {
		t.Fatalf("unexpected type: %s", r.Type)
	}
}

func TestChoiceMultipartImage(t *testing.T) {
	c := mustClient(t)
	f, err := os.Open("tests/fixtures/pump.jpg")
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer f.Close()
	r, err := c.Decisions.Choice(context.Background(), &ChoiceParams{
		Question: "What type of equipment is shown?",
		Choices:  []interface{}{"pump", "valve", "motor", "compressor"},
	}, WithFile("image", "pump.jpg", f))
	if err != nil {
		t.Fatalf("ChoiceMultipartImage: %v", err)
	}
	logResult(t, "choice (multipart pump.jpg)", r)
	if r.Status != "answered" && r.Status != "abstained" {
		t.Fatalf("unexpected status: %s", r.Status)
	}
}

func TestBooleanMultipartPDF(t *testing.T) {
	c := mustClient(t)
	f, err := os.Open("tests/fixtures/dossier-sinistre.pdf")
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer f.Close()
	r, err := c.Decisions.Boolean(context.Background(), &BooleanParams{
		Question: "Le sinistre a-t-il eu lieu à Lyon ?",
		State:    "Pièce jointe : un dossier de sinistre automobile. Répondez uniquement d'après le contenu du dossier.",
	}, WithFile("document", "dossier-sinistre.pdf", f))
	if err != nil {
		t.Fatalf("BooleanMultipartPDF: %v", err)
	}
	logResult(t, "boolean (multipart PDF)", r)
	if r.Status != "answered" && r.Status != "abstained" {
		t.Fatalf("unexpected status: %s", r.Status)
	}
}

func TestBatch(t *testing.T) {
	c := mustClient(t)
	r, err := c.Batch.Create(context.Background(), &BatchParams{
		State: "I was double-charged and support never replied.",
		Questions: map[string]BatchQuestion{
			"urgent": {Type: "boolean", Instructions: "Is this urgent?"},
			"team":   {Type: "choice", Instructions: "Which team?", Criteria: []interface{}{"billing", "technical"}},
		},
	})
	if err != nil {
		t.Fatalf("Batch: %v", err)
	}
	logResult(t, "batch", r)
	if _, ok := r.Answers["urgent"]; !ok {
		t.Fatal("missing 'urgent' answer")
	}
}

func TestListModels(t *testing.T) {
	c := mustClient(t)
	r, err := c.Models.List(context.Background())
	if err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	logResult(t, "models.list", r)
	if len(r.Models) == 0 {
		t.Fatal("no models returned")
	}
}

func TestCapabilities(t *testing.T) {
	c := mustClient(t)
	r, err := c.Models.Capabilities(context.Background())
	if err != nil {
		t.Fatalf("Capabilities: %v", err)
	}
	logResult(t, "capabilities", r)
	if r.Model == nil || *r.Model == "" {
		t.Fatal("no model in capabilities")
	}
}

func intPtr(i int) *int       { return &i }
