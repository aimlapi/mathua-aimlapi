package leanverify

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const sandboxNamespace = "MathuaSandbox"

var (
	// Allowed standard Lean 4 axioms matching Audit.lean and ADR-063.
	allowedAxioms = map[string]bool{
		"propext":          true,
		"Quot.sound":       true,
		"Classical.choice": true,
	}

	// Forbidden constructs in untrusted learner proof bodies (checked after
	// stripping comments so comments cannot hide tokens and prose comments do
	// not trigger false positives, while unclosed block comments are rejected).
	forbiddenPatterns = []struct {
		re     *regexp.Regexp
		reason string
	}{
		{regexp.MustCompile(`\bsorry\b`), "sorry is not permitted in a verified proof"},
		{regexp.MustCompile(`\badmit\b`), "admit is not permitted in a verified proof"},
		{regexp.MustCompile(`\baxiom\b`), "custom axioms are not permitted"},
		{regexp.MustCompile(`\bunsafe\b`), "unsafe declarations are not permitted"},
		{regexp.MustCompile(`@\[[^\]]*\b(extern|implemented_by|csimp|export)\b`), "foreign or compiler-override attributes are not permitted"},
		{regexp.MustCompile(`#(?:eval|exec|print|check|reduce|synth|guard_msgs)\b`), "meta-commands are not permitted in proof bodies"},
		{regexp.MustCompile(`\bimport\b`), "imports are owned by the exercise header"},
		{regexp.MustCompile(`\bset_option\b`), "options such as maxHeartbeats are owned by the server"},
		{regexp.MustCompile(`\b(?:run_cmd|run_elab|elab|elab_rules|macro|macro_rules|syntax|declare_syntax_cat)\b`), "metaprogramming commands are not permitted"},
		{regexp.MustCompile(`\b(?:opaque|partial|noncomputable|theorem|lemma|def|abbrev|structure|inductive|class|instance|namespace|section|end|open)\b`), "top-level declarations are owned by the server"},
		{regexp.MustCompile(`\b(?:IO|System|Lean\.Elab|Lean\.Meta|Lean\.Core)\b`), "IO and compiler internals are not permitted"},
	}

	diagHeaderRe  = regexp.MustCompile(`^<stdin>:(\d+):(\d+):\s*(error|warning|info):\s*(.*)$`)
	axiomsListRe  = regexp.MustCompile(`'([^']+)'\s+depends on axioms:\s*\[([^\]]*)\]`)
	noAxiomsRe    = regexp.MustCompile(`'([^']+)'\s+does not depend on any axioms`)
	validIdentRe  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_']*$`)
	validModuleRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.]*$`)
)

// stripLeanComments replaces line comments (--) and nested block comments
// (/- ... -/) with spaces while preserving newlines. Returns an error on
// unclosed block comments so a learner cannot comment out server-owned footer
// checks.
func stripLeanComments(src string) (string, error) {
	var b strings.Builder
	b.Grow(len(src))
	depth := 0
	for i := 0; i < len(src); {
		ch := src[i]
		var nxt byte
		if i+1 < len(src) {
			nxt = src[i+1]
		}
		if depth > 0 {
			if ch == '/' && nxt == '-' {
				depth++
				b.WriteString("  ")
				i += 2
				continue
			}
			if ch == '-' && nxt == '/' {
				depth--
				b.WriteString("  ")
				i += 2
				continue
			}
			if ch == '\n' {
				b.WriteByte('\n')
			} else {
				b.WriteByte(' ')
			}
			i++
			continue
		}
		if ch == '/' && nxt == '-' {
			depth = 1
			b.WriteString("  ")
			i += 2
			continue
		}
		if ch == '-' && nxt == '-' {
			for i < len(src) && src[i] != '\n' {
				b.WriteByte(' ')
				i++
			}
			continue
		}
		b.WriteByte(ch)
		i++
	}
	if depth != 0 {
		return "", fmt.Errorf("unclosed block comment in proof body")
	}
	return b.String(), nil
}

// ValidateBody enforces size, line-count, comment-balance and static safety
// rules on an untrusted learner proof body before Lean ever parses it.
func ValidateBody(body string) error {
	return ValidateBodyWithDisallowed(body, nil)
}

// ValidateBodyWithDisallowed enforces ValidateBody plus an optional set of
// disallowed tactic names (used by manual-challenge mode to forbid automation
// such as omega or grind on exercises designed to practice manual proofs).
func ValidateBodyWithDisallowed(body string, disallowed []string) error {
	if len(body) > MaxBodyBytes {
		return fmt.Errorf("proof body exceeds maximum size of %d bytes", MaxBodyBytes)
	}
	normalized := strings.ReplaceAll(body, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	if len(lines) > MaxBodyLines {
		return fmt.Errorf("proof body exceeds maximum length of %d lines", MaxBodyLines)
	}
	if strings.ContainsRune(normalized, 0) {
		return fmt.Errorf("proof body contains a NUL byte")
	}
	stripped, err := stripLeanComments(normalized)
	if err != nil {
		return err
	}
	if strings.TrimSpace(stripped) == "" {
		return fmt.Errorf("enter at least one Lean tactic before checking")
	}
	for _, rule := range forbiddenPatterns {
		if rule.re.MatchString(stripped) {
			return fmt.Errorf("%s", rule.reason)
		}
	}
	for _, tactic := range disallowed {
		tok := strings.TrimSpace(tactic)
		if tok == "" || !validIdentRe.MatchString(tok) {
			continue
		}
		re := regexp.MustCompile(`\b` + regexp.QuoteMeta(tok) + `\b`)
		if re.MatchString(stripped) {
			return fmt.Errorf("manual challenge mode forbids %q; write the proof steps explicitly", tok)
		}
	}
	return nil
}

// AssembleSource wraps the server-owned header and the validated learner body
// inside an isolated namespace and appends a server-owned kernel type-equality
// replay plus `#print axioms` audit.
func AssembleSource(req Request) (source string, bodyStartLine int, err error) {
	profile := req.Profile
	if profile == "" {
		profile = ProfileInitStd
	}
	if profile != ProfileInitStd && profile != ProfileMathlib {
		return "", 0, fmt.Errorf("unsupported Lean verification profile %q", req.Profile)
	}
	if profile != ProfileMathlib && len(req.Imports) > 0 {
		return "", 0, fmt.Errorf("imports are only allowed in the mathlib verification profile")
	}
	if profile == ProfileMathlib {
		if len(req.Imports) == 0 {
			return "", 0, fmt.Errorf("mathlib profile requires at least one selective import")
		}
		for _, mod := range req.Imports {
			trimmed := strings.TrimSpace(mod)
			if !validModuleRe.MatchString(trimmed) || trimmed == "Mathlib" {
				return "", 0, fmt.Errorf("invalid or overly broad Mathlib import %q", mod)
			}
		}
	}
	if !validIdentRe.MatchString(req.TheoremName) {
		return "", 0, fmt.Errorf("invalid theorem name %q", req.TheoremName)
	}
	if strings.TrimSpace(req.Header) == "" || strings.TrimSpace(req.GoalType) == "" {
		return "", 0, fmt.Errorf("exercise header and goal type are required")
	}
	if err := ValidateBodyWithDisallowed(req.Body, req.DisallowedTactics); err != nil {
		return "", 0, err
	}

	var b strings.Builder
	for _, mod := range req.Imports {
		b.WriteString("import " + strings.TrimSpace(mod) + "\n")
	}
	if profile == ProfileMathlib {
		b.WriteString("set_option maxHeartbeats 400000\n")
	} else {
		b.WriteString("set_option maxHeartbeats 200000\n")
	}
	b.WriteString("set_option linter.unusedVariables false\n")
	b.WriteString("namespace " + sandboxNamespace + "\n")
	if trimmed := strings.TrimSpace(req.Preamble); trimmed != "" {
		b.WriteString(trimmed)
		b.WriteString("\n")
	}
	b.WriteString(strings.TrimRight(req.Header, " \t\r\n"))
	b.WriteString("\n")

	bodyStartLine = strings.Count(b.String(), "\n") + 1
	normalizedBody := strings.ReplaceAll(req.Body, "\r\n", "\n")
	for _, line := range strings.Split(normalizedBody, "\n") {
		if strings.TrimSpace(line) == "" {
			b.WriteString("\n")
		} else {
			b.WriteString("  ")
			b.WriteString(line)
			b.WriteString("\n")
		}
	}

	qualified := sandboxNamespace + "." + req.TheoremName
	b.WriteString("end " + sandboxNamespace + "\n")
	b.WriteString("example : " + strings.TrimSpace(req.GoalType) + " := @" + qualified + "\n")
	b.WriteString("#print axioms " + qualified + "\n")
	return b.String(), bodyStartLine, nil
}

// ParseOutput parses Lean 4 stdout/stderr into structured diagnostics (mapped
// back to learner body lines), parsed unsolved tactic goals and the verified
// axiom list.
func ParseOutput(stdout, stderr string, theoremName string, bodyStartLine int, bodyLineCount int) (
	diags []Diagnostic,
	goals []Goal,
	axioms []string,
	sawAxiomLine bool,
	disallowedAxioms []string,
) {
	combined := strings.ReplaceAll(stdout+"\n"+stderr, "\r\n", "\n")
	lines := strings.Split(combined, "\n")
	expectedQualified := sandboxNamespace + "." + theoremName

	var curDiag *Diagnostic
	var curMsg strings.Builder
	flushDiag := func() {
		if curDiag == nil {
			return
		}
		curDiag.Message = strings.TrimSpace(curMsg.String())
		curMsg.Reset()
		if curDiag.Severity == "info" && isAxiomSummary(curDiag.Message, expectedQualified) {
			curDiag = nil
			return
		}
		if curDiag.Message != "" {
			diags = append(diags, *curDiag)
			if strings.Contains(curDiag.Message, "unsolved goals") {
				goals = append(goals, parseUnsolvedGoals(curDiag.Message)...)
			}
		}
		curDiag = nil
	}

	for _, raw := range lines {
		if m := noAxiomsRe.FindStringSubmatch(raw); m != nil && m[1] == expectedQualified {
			sawAxiomLine = true
			continue
		}
		if m := axiomsListRe.FindStringSubmatch(raw); m != nil && m[1] == expectedQualified {
			sawAxiomLine = true
			for _, part := range strings.Split(m[2], ",") {
				ax := strings.TrimSpace(part)
				if ax == "" {
					continue
				}
				axioms = append(axioms, ax)
				if !allowedAxioms[ax] {
					disallowedAxioms = append(disallowedAxioms, ax)
				}
			}
			continue
		}

		if m := diagHeaderRe.FindStringSubmatch(raw); m != nil {
			flushDiag()
			absLine, _ := strconv.Atoi(m[1])
			col, _ := strconv.Atoi(m[2])
			relLine := absLine - bodyStartLine + 1
			if relLine < 1 {
				relLine = 1
			}
			if bodyLineCount > 0 && relLine > bodyLineCount {
				relLine = bodyLineCount
			}
			// Undo the 2-space body indentation when reporting column.
			if col > 2 {
				col -= 2
			}
			curDiag = &Diagnostic{
				Line:     relLine,
				Column:   col,
				Severity: m[3],
			}
			curMsg.WriteString(m[4])
			continue
		}

		if curDiag != nil {
			if curMsg.Len() > 0 {
				curMsg.WriteByte('\n')
			}
			curMsg.WriteString(raw)
		}
	}
	flushDiag()
	return diags, goals, axioms, sawAxiomLine, disallowedAxioms
}

func isAxiomSummary(msg, qualified string) bool {
	return strings.Contains(msg, "'"+qualified+"' depends on axioms:") ||
		strings.Contains(msg, "'"+qualified+"' does not depend on any axioms")
}

// parseUnsolvedGoals splits Lean's `unsolved goals` diagnostic message into
// structured Goal cards (hypotheses above `⊢`, target below).
func parseUnsolvedGoals(msg string) []Goal {
	idx := strings.Index(msg, "unsolved goals")
	if idx < 0 {
		return nil
	}
	rest := strings.TrimSpace(msg[idx+len("unsolved goals"):])
	if rest == "" {
		return nil
	}
	blocks := strings.Split(rest, "\n\n")
	var out []Goal
	for _, blk := range blocks {
		blk = strings.TrimSpace(blk)
		if blk == "" {
			continue
		}
		var hyps []string
		var targetLines []string
		inTarget := false
		for _, line := range strings.Split(blk, "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			if strings.HasPrefix(trimmed, "⊢") {
				inTarget = true
				targetLines = append(targetLines, strings.TrimSpace(strings.TrimPrefix(trimmed, "⊢")))
			} else if inTarget {
				targetLines = append(targetLines, trimmed)
			} else {
				hyps = append(hyps, trimmed)
			}
		}
		if len(targetLines) > 0 {
			out = append(out, Goal{
				Hypotheses: hyps,
				Target:     strings.Join(targetLines, " "),
			})
		}
	}
	return out
}
