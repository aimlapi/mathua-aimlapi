// Package leanverify runs untrusted Lean 4 learner proof bodies inside a
// four-layer sandbox (static pre-filter, Bubblewrap OS isolation, deterministic
// heartbeat/memory/wall limits and kernel type+axiom replay) and exposes a
// Fly.io remote client with ADR-006 Unavailable failover.
package leanverify

import "context"

const (
	// ProfileInitStd restricts verification to Lean 4 Init/Std with zero Mathlib.
	// Phase 3 benchmarks verified 147-167 MB incremental PSS and 228 ms p95 on this tier.
	ProfileInitStd = "init_std"

	// ProfileMathlib enables selective server-owned Mathlib 4 imports (such as
	// Mathlib.Tactic.Ring and Mathlib.Data.Real.Basic) inside the same
	// read-only Bubblewrap sandbox using precompiled .olean artifacts.
	ProfileMathlib = "mathlib"

	// MaxBodyBytes caps untrusted learner proof submissions.
	MaxBodyBytes = 8192
	// MaxBodyLines caps line count in learner proof submissions.
	MaxBodyLines = 120
)

// Request describes one server-owned theorem and an untrusted learner proof body.
// Imports, Preamble, Header, TheoremName and GoalType are always supplied by
// the server's private exercise catalogue, never trusted from the browser.
type Request struct {
	Profile           string   `json:"profile"`
	Imports           []string `json:"imports,omitempty"`
	Preamble          string   `json:"preamble,omitempty"`
	Header            string   `json:"header"`
	TheoremName       string   `json:"theorem_name"`
	GoalType          string   `json:"goal_type"`
	Body              string   `json:"body"`
	DisallowedTactics []string `json:"disallowed_tactics,omitempty"`
	CursorLine        int      `json:"cursor_line,omitempty"`
	CursorColumn      int      `json:"cursor_column,omitempty"`
}

// RuntimeStats exposes Lean 4 verifier utilization and circuit-breaker state
// for Prometheus scraping (mirroring grader.SymPyRuntimeStats).
type RuntimeStats struct {
	Mode               string
	Sandboxed          bool
	MathlibReady       bool
	PoolSize           int
	ActiveWorkers      int
	CircuitOpen        bool
	VerifiedTotal      uint64
	RejectedTotal      uint64
	UnavailableTotal   uint64
	TotalDurationNanos uint64
	RemoteFailures     int64
}

// Diagnostic is one structured Lean 4 compiler message mapped back to 1-based
// coordinates within the learner's proof body.
type Diagnostic struct {
	Line       int    `json:"line"`
	Column     int    `json:"column"`
	Severity   string `json:"severity"`
	Category   string `json:"category,omitempty"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion,omitempty"`
}

// Goal represents one unsolved tactic goal parsed from Lean 4 output for the
// interactive Infoview panel.
type Goal struct {
	Hypotheses []string `json:"hypotheses,omitempty"`
	Target     string   `json:"target"`
}

// Result is the structured verdict returned by both local and remote verifiers.
// When Unavailable is true, ADR-006 applies: callers must never penalize the
// learner or write a failed attempt.
type Result struct {
	Verified        bool         `json:"verified"`
	Unavailable     bool         `json:"unavailable,omitempty"`
	Retryable       bool         `json:"retryable,omitempty"`
	StatusCategory  string       `json:"status_category,omitempty"`
	EnvironmentHint string       `json:"environment_hint,omitempty"`
	Feedback        string       `json:"feedback"`
	Diagnostics     []Diagnostic `json:"diagnostics,omitempty"`
	Goals           []Goal       `json:"goals,omitempty"`
	CursorGoals     []Goal       `json:"cursor_goals,omitempty"`
	Axioms          []string     `json:"axioms,omitempty"`
	ElapsedMs       int64        `json:"elapsed_ms,omitempty"`
}

// Verifier verifies a single Lean 4 formal-proof submission.
type Verifier interface {
	Verify(ctx context.Context, req Request) Result
}

// CursorInspector is an optional verifier surface for interactive cursor-line
// goal inspection. Final grading always uses Verifier.Verify.
type CursorInspector interface {
	CheckGoalAtCursor(ctx context.Context, req Request) Result
}
