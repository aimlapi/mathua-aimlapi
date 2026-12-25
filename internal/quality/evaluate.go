package quality

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Options struct {
	Grade       GradeFunc
	SkipGrading bool
	Deep        DeepVerifier
}

// Evaluate runs the fast deterministic and semantic layers. Expensive formal
// verification is optional and records its result separately; it never
// certifies prose quality, pedagogy or unformalised semantics.
func Evaluate(item Item, opts Options) (res Result) {
	defer func() {
		if r := recover(); r != nil {
			res = Result{
				QuestionID: item.QuestionID, ConceptID: item.ConceptID, KPOrdinal: item.KPOrdinal,
				PolicyVersion: PolicyVersion, Dimensions: map[Dimension]DimensionResult{},
				Findings: []Finding{finding(DefectValidationError, CategoryMathCorrectness, DimMathematicalCorrectness,
					SeverityCritical, "the quality evaluator could not validate this item safely",
					fmt.Sprintf("panic: %v", r), "Inspect the malformed question, answer or explanation and repair the record.")},
				Disposition: DispositionReject, CriticalFailure: true, HumanReviewRequired: true,
				SuggestedCorrection: "Inspect the malformed question, answer or explanation and repair the record.",
				EvaluatedAt:         time.Now().UTC(),
			}
			for _, d := range AllDimensions {
				res.Dimensions[d] = DimensionResult{Score: 0, Status: DimensionStatusFail}
			}
		}
	}()
	res = Result{
		QuestionID:    item.QuestionID,
		ConceptID:     item.ConceptID,
		KPOrdinal:     item.KPOrdinal,
		PolicyVersion: PolicyVersion,
		Dimensions:    map[Dimension]DimensionResult{},
		Findings:      []Finding{},
		EvaluatedAt:   time.Now().UTC(),
	}
	for _, d := range AllDimensions {
		res.Dimensions[d] = DimensionResult{Score: 1.0, Status: DimensionStatusPass}
	}

	add := func(fs ...Finding) {
		for _, f := range fs {
			dup := false
			for _, old := range res.Findings {
				if old.Code == f.Code && old.Message == f.Message && old.Evidence == f.Evidence {
					dup = true
					break
				}
			}
			if !dup {
				res.Findings = append(res.Findings, f)
			}
		}
	}

	// Fast structural/semantic checks.
	add(detectCircularOrMissing(item)...)
	add(detectTautology(item)...)
	add(detectPremiseContradictions(item)...)
	add(detectExplanationMismatch(item)...)
	add(detectConceptMismatch(item)...)
	add(detectLanguage(item)...)

	// Deterministic mathematical verification.
	mathFindings := verifyItemMath(item)
	add(mathFindings...)
	mathVerified := len(mathFindings) > 0 || deterministicMathCheckAvailable(item)
	if mathVerified && len(mathFindings) == 0 {
		res.Dimensions[DimMathematicalCorrectness] = DimensionResult{Score: 1.0, Status: DimensionStatusPass,
			Explanation: "independent deterministic evaluation agrees with the answer key"}
	} else if !mathVerified {
		res.Dimensions[DimMathematicalCorrectness] = DimensionResult{Score: 0.8, Status: DimensionStatusPartial,
			Explanation: "no closed-form independent check was available; logical checks and grader consistency applied"}
	}

	// Grading compatibility is a separate axis from mathematical correctness.
	if opts.SkipGrading {
		res.Dimensions[DimGradingCompatibility] = DimensionResult{Score: 0.7, Status: DimensionStatusUnverified,
			Explanation: "grading compatibility check was skipped by configuration"}
	} else {
		if item.GradingType == "" {
			res.Dimensions[DimGradingCompatibility] = DimensionResult{Score: 0.7, Status: DimensionStatusUnverified,
				Explanation: "no grading type metadata was supplied"}
		} else {
			gfs := checkGrading(item, opts.Grade)
			add(gfs...)
			if len(gfs) == 0 && gradingRuntimeUnavailable(item, opts.Grade) {
				res.Dimensions[DimGradingCompatibility] = DimensionResult{Score: 0.7, Status: DimensionStatusUnverified,
					Explanation: "the symbolic grading runtime was unavailable"}
			}
		}
	}

	// Optional formal verification of a proposition.
	if item.Formal != nil && opts.Deep != nil {
		dr := opts.Deep.Verify(*item.Formal)
		res.FormalVerification = &dr
		if dr.Status == DeepRejected {
			add(finding(DefectWrongAnswer, CategoryMathCorrectness, DimMathematicalCorrectness, SeverityHigh,
				"formal verification did not accept the stated proposition",
				fmt.Sprintf("%s:%s: %s", item.Formal.File, item.Formal.Declaration, dr.Message),
				"Review the formal statement and its relation to the prose question; a failed or unfinished formal check is not proof of falsehood."))
		}
	}

	// Apply findings to dimensions and compute the disposition. Critical
	// correctness failures always reject, independent of other scores.
	severityRank := map[Severity]int{SeverityLow: 1, SeverityMedium: 2, SeverityHigh: 3, SeverityCritical: 4}
	reject := false
	needsReview := false
	humanReview := false
	for _, f := range res.Findings {
		if f.Severity == SeverityCritical {
			res.CriticalFailure = true
			reject = true
		}
		if f.RequiresHumanReview || f.Severity == SeverityHigh {
			needsReview = true
		}
		if f.RequiresHumanReview {
			humanReview = true
		}
		d := res.Dimensions[f.Dimension]
		target := 1.0
		status := DimensionStatusPass
		switch f.Severity {
		case SeverityCritical:
			target, status = 0.0, DimensionStatusFail
		case SeverityHigh:
			target, status = 0.25, DimensionStatusFail
		case SeverityMedium:
			target, status = 0.6, DimensionStatusWarning
		case SeverityLow:
			target, status = 0.85, DimensionStatusWarning
		}
		if severityRank[f.Severity] >= 3 || d.Score > target {
			if d.Score > target {
				d.Score = target
				d.Status = status
			}
		}
		if d.Explanation == "" {
			d.Explanation = f.Message
		} else if f.Severity == SeverityCritical || f.Severity == SeverityHigh {
			d.Explanation = f.Message
		}
		res.Dimensions[f.Dimension] = d
	}

	// Metadata-sensitive dimensions.
	if item.ConceptTitle == "" && item.ConceptDescription == "" {
		d := res.Dimensions[DimConceptAlignment]
		if d.Score > 0.75 {
			d.Score = 0.75
		}
		if d.Status == DimensionStatusPass {
			d.Status = DimensionStatusPartial
			d.Explanation = "no concept title or knowledge-point description was supplied for alignment review"
		}
		res.Dimensions[DimConceptAlignment] = d
	}
	if item.KPOrdinal == 0 || item.KPOrdinal > 3 {
		d := res.Dimensions[DimDifficultyAppropriateness]
		if d.Score > 0.75 {
			d.Score = 0.75
		}
		if d.Status == DimensionStatusPass {
			d.Status = DimensionStatusPartial
			d.Explanation = "no knowledge-point ordinal was supplied"
		}
		res.Dimensions[DimDifficultyAppropriateness] = d
	}
	// Yes/no items have a 50 percent guess floor; record low discrimination
	// without automatically rejecting a legitimate conceptual check.
	if a := strings.ToLower(strings.TrimSpace(item.Answer)); a == "yes" || a == "no" || a == "true" || a == "false" {
		d := res.Dimensions[DimDiagnosticDiscrimination]
		if d.Score > 0.55 {
			d.Score = 0.55
			if d.Status == DimensionStatusPass {
				d.Status = DimensionStatusLimited
				d.Explanation = "binary answer has a 50 percent guess floor"
			}
		}
		res.Dimensions[DimDiagnosticDiscrimination] = d
	}

	if reject {
		res.Disposition = DispositionReject
	} else if needsReview {
		res.Disposition = DispositionNeedsReview
	} else if len(res.Findings) > 0 {
		res.Disposition = DispositionWarning
	} else {
		res.Disposition = DispositionPass
	}
	res.HumanReviewRequired = humanReview || res.Disposition == DispositionNeedsReview
	if res.CriticalFailure {
		res.HumanReviewRequired = true
	}

	// Human-readable summary and correction suggestion.
	if len(res.Findings) == 0 {
		res.Explanation = "no defects detected by the deterministic quality policy"
	} else {
		parts := make([]string, 0, len(res.Findings))
		for _, f := range res.Findings {
			parts = append(parts, fmt.Sprintf("[%s/%s] %s", f.Severity, f.Code, f.Message))
		}
		res.Explanation = strings.Join(parts, "; ")
		for _, f := range res.Findings {
			if f.SuggestedCorrection != "" {
				res.SuggestedCorrection = f.SuggestedCorrection
				break
			}
		}
	}
	// Stable order of findings: severity descending, then code.
	sort.SliceStable(res.Findings, func(i, j int) bool {
		si, sj := severityRank[res.Findings[i].Severity], severityRank[res.Findings[j].Severity]
		if si != sj {
			return si > sj
		}
		return res.Findings[i].Code < res.Findings[j].Code
	})
	return res
}

func deterministicMathCheckAvailable(item Item) bool {
	if extractExpressionCandidate(item.Question) != "" {
		if _, ok := evalArithmetic(extractExpressionCandidate(item.Question)); ok {
			return true
		}
	}
	q := strings.ToLower(item.Question)
	if strings.Contains(q, "derivative") || strings.Contains(q, "d/dx") ||
		(strings.Contains(q, "integral") && strings.Contains(q, "x")) ||
		(strings.Contains(q, "solve") && strings.Contains(q, "x")) {
		return true
	}
	if item.Facts != nil {
		if _, ok := item.Facts["answer"]; ok {
			return true
		}
	}
	return false
}

func gradingRuntimeUnavailable(item Item, grade GradeFunc) bool {
	if item.GradingType == "" {
		return false
	}
	if grade == nil {
		// The router reports Unavailable when SymPy is absent; test with the
		// key itself.
		r := graderResult(item, nil)
		return r.Unavailable
	}
	// A supplied custom grader is assumed available; its own result was
	// already checked in checkGrading.
	return false
}

// CacheStats exposes cache effectiveness for admin and audit reports.
