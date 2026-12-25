package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/quality"
	"github.com/chuma-beep/mathua/internal/storage"
)

func TestReportQualityPayloadExposesAuditFields(t *testing.T) {
	s := &Server{}
	report := &storage.QuestionReport{
		ID:          7,
		ConceptID:   "prob.mv.wishart",
		Question:    "A Wishart matrix has 57 degrees of freedom. How many degrees of freedom does it have?",
		Expected:    "57",
		GradingType: "numeric",
		AnswerGiven: "57",
		Reason:      "ambiguous",
		Status:      "open",
		Source:      "generator",
		Explanation: "The degrees of freedom is 57.",
	}
	res := s.evaluateReportQuality(quality.NewEvaluator(quality.Options{}), report)
	if res.Disposition != quality.DispositionReject {
		t.Fatalf("expected reported tautology to reject, got %s", res.Disposition)
	}
	payload := reportQualityPayload(report, res)
	for _, key := range []string{
		"defect_categories", "defect_codes", "original_question", "expected_answer",
		"actual_learner_answer", "concept_id", "validation_findings",
		"dimension_scores", "recommended_correction", "resolution_status",
	} {
		if _, ok := payload[key]; !ok {
			t.Errorf("quality payload missing %q", key)
		}
	}
	if payload["original_question"] != report.Question || payload["expected_answer"] != report.Expected || payload["actual_learner_answer"] != report.AnswerGiven {
		t.Fatalf("quality payload did not preserve report fields: %#v", payload)
	}
}

func TestAdminReportQualityStatsPaginatesAllReports(t *testing.T) {
	s := testServer(t)
	for i := 0; i < 205; i++ {
		if _, err := s.repo.CreateReport(storage.QuestionReport{
			ReporterID:  "test",
			ConceptID:   "a",
			Kind:        "question",
			Question:    "What is 1+1?",
			Expected:    "2",
			GradingType: "numeric",
			AnswerGiven: "2",
			Status:      "open",
			Source:      "practice",
			Reason:      "other",
			CreatedAt:   time.Now(),
		}); err != nil {
			t.Fatalf("create report %d: %v", i, err)
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/api/admin/reports?stats=1", nil)
	rec := httptest.NewRecorder()
	s.handleAdminReportQualityStats(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode quality stats: %v", err)
	}
	if got := payload["total_reports"]; got != float64(205) {
		t.Fatalf("total_reports=%v want 205", got)
	}
	if _, ok := payload["scope_limit"]; ok {
		t.Fatalf("scope_limit should be absent: %v", payload["scope_limit"])
	}
}
