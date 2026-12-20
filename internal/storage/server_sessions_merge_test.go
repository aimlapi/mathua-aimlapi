package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestMergeServerSessionsPreservesConcurrentQuestions(t *testing.T) {
	ctx := context.Background()
	repo := newTestStore(t)
	merger, ok := repo.(ServerSessionMerger)
	if !ok {
		t.Fatalf("store %T lacks ServerSessionMerger", repo)
	}
	kind, key := "study_expected", "student-1|concept-1"
	expires := "2026-12-19T00:00:00Z"
	merge := func(question, answer string) func(string) (string, error) {
		return func(existing string) (string, error) {
			return mergeStudyJSON(existing, question, answer)
		}
	}
	if _, err := merger.MergeServerSessions(ctx, []ServerSessionMerge{
		{Kind: kind, Key: key, ExpiresAt: expires, Merge: merge("Q1", "1")},
	}); err != nil {
		t.Fatalf("first merge: %v", err)
	}
	values, err := merger.MergeServerSessions(ctx, []ServerSessionMerge{
		{Kind: kind, Key: key, ExpiresAt: expires, Merge: merge("Q2", "2")},
	})
	if err != nil {
		t.Fatalf("second merge: %v", err)
	}
	if len(values) != 1 || !containsAll(values[0], `"Q1"`, `"Q2"`, `"1"`, `"2"`) {
		t.Fatalf("merged value lost questions: %s", values)
	}
	// A merge that returns the same value must still be idempotent.
	values, err = merger.MergeServerSessions(ctx, []ServerSessionMerge{
		{Kind: kind, Key: key, ExpiresAt: expires, Merge: merge("Q1", "1")},
	})
	if err != nil || len(values) != 1 || !containsAll(values[0], `"Q1"`, `"Q2"`) {
		t.Fatalf("idempotent merge: values=%v err=%v", values, err)
	}
}

func TestMergeServerSessionsBatchAcrossChunks(t *testing.T) {
	ctx := context.Background()
	repo := newTestStore(t)
	merger, ok := repo.(ServerSessionMerger)
	if !ok {
		t.Fatalf("store %T lacks ServerSessionMerger", repo)
	}
	expires := "2026-12-20T00:00:00Z"
	makeUpdate := func(kind, key, question, answer string) ServerSessionMerge {
		return ServerSessionMerge{
			Kind: kind, Key: key, ExpiresAt: expires,
			Merge: func(existing string) (string, error) {
				return mergeStudyJSON(existing, question, answer)
			},
		}
	}
	// More than one 100-row Postgres batch, deliberately supplied in reverse
	// key order so the storage layer must sort its locks and return outputs in
	// caller order.
	const total = 235
	updates := make([]ServerSessionMerge, 0, total)
	for i := total - 1; i >= 0; i-- {
		kind := "study_expected"
		if i%2 == 0 {
			kind = "study_expected_other"
		}
		updates = append(updates, makeUpdate(kind, fmt.Sprintf("student-%03d|concept", i), fmt.Sprintf("Q%d", i), fmt.Sprintf("A%d", i)))
	}
	values, err := merger.MergeServerSessions(ctx, updates)
	if err != nil {
		t.Fatalf("batch merge: %v", err)
	}
	if len(values) != len(updates) {
		t.Fatalf("values len = %d, want %d", len(values), len(updates))
	}
	for i, value := range values {
		if !containsAll(value, fmt.Sprintf(`"Q%d"`, total-1-i), fmt.Sprintf(`"A%d"`, total-1-i)) {
			t.Fatalf("value[%d] = %s", i, value)
		}
	}
	// A second batch updates the same keys with another question, proving the
	// read/merge path saw the committed rows across chunk boundaries.
	second := make([]ServerSessionMerge, 0, total)
	for i := total - 1; i >= 0; i-- {
		kind := "study_expected"
		if i%2 == 0 {
			kind = "study_expected_other"
		}
		second = append(second, makeUpdate(kind, fmt.Sprintf("student-%03d|concept", i), fmt.Sprintf("R%d", i), fmt.Sprintf("B%d", i)))
	}
	merged, err := merger.MergeServerSessions(ctx, second)
	if err != nil {
		t.Fatalf("second batch merge: %v", err)
	}
	for i, value := range merged {
		idx := total - 1 - i
		if !containsAll(value, fmt.Sprintf(`"Q%d"`, idx), fmt.Sprintf(`"R%d"`, idx)) {
			t.Fatalf("merged[%d] = %s", i, value)
		}
	}
}

func mergeStudyJSON(existing, question, answer string) (string, error) {
	// Small independent JSON merge for the storage test so it does not depend
	// on the engine package.
	out := map[string]map[string]string{}
	if existing != "" {
		if err := json.Unmarshal([]byte(existing), &out); err != nil {
			return "", err
		}
	}
	out[question] = map[string]string{"answer": answer, "explanation": "why"}
	blob, err := json.Marshal(out)
	return string(blob), err
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !strings.Contains(s, p) {
			return false
		}
	}
	return true
}
