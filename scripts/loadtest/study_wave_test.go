package main

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestParseArithmetic(t *testing.T) {
	cases := map[string]string{
		"$4 + 8 = ?$":        "12",
		`\(13 + 7 = ?\)`:     "20",
		"What is 6 + 9?":     "15",
		"$4 - 8 = ?$":        "",
		"no arithmetic here": "",
	}
	for question, want := range cases {
		got, ok := parseArithmetic(question)
		if want == "" {
			if ok {
				t.Errorf("parseArithmetic(%q) = %q, want failure", question, got)
			}
			continue
		}
		if !ok || got != want {
			t.Errorf("parseArithmetic(%q) = %q, %v; want %q", question, got, ok, want)
		}
	}
}

func TestReadErrorReasonIsShortAndSafe(t *testing.T) {
	for _, tc := range []struct {
		body string
		want string
	}{
		{`{"error":"no server-side record of this question; re-serve it"}`, "no server-side record of this question; re-serve it"},
		{`{"error":{"message":"submission expired"}}`, "submission expired"},
		{"  line one\nline two\t ", "line one line two"},
		{strings.Repeat("x", 400), strings.Repeat("x", 180)},
		{``, ""},
	} {
		resp := &http.Response{Body: io.NopCloser(strings.NewReader(tc.body)), StatusCode: http.StatusConflict}
		if got := readErrorReason(resp); got != tc.want {
			t.Errorf("readErrorReason(%q) = %q, want %q", tc.body, got, tc.want)
		}
	}
}

func TestPhaseStatsTracksReasonAndTargetLag(t *testing.T) {
	stats := newPhaseStats()
	target := time.Unix(100, 0)
	stats.recordWithReason(target, target.Add(10*time.Millisecond), target.Add(110*time.Millisecond), http.StatusConflict, nil, "submission expired")
	stats.record(target, target, target.Add(20*time.Millisecond), http.StatusOK, nil)
	stats.record(target, target, target.Add(30*time.Millisecond), 0, errors.New("dial failed"))

	if stats.success != 1 || stats.failures != 2 {
		t.Fatalf("success=%d failures=%d", stats.success, stats.failures)
	}
	if stats.reasonCounts["submission expired"] != 1 || stats.reasonSamples["submission expired"] == "" {
		t.Fatalf("reason tracking = %+v samples=%+v", stats.reasonCounts, stats.reasonSamples)
	}
	if stats.statusCounts[http.StatusConflict] != 1 || stats.statusCounts[http.StatusOK] != 1 {
		t.Fatalf("status counts = %+v", stats.statusCounts)
	}
}
