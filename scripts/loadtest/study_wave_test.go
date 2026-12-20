package main

import (
	"crypto/tls"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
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
		body := io.NopCloser(strings.NewReader(tc.body))
		if got := readErrorReason(body); got != tc.want {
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

func TestPhaseStatsRecordsRawErrorDetails(t *testing.T) {
	p := newPhaseStats()
	now := time.Now().UTC()
	p.recordWithReason(time.Time{}, now, now.Add(time.Second), 0, errors.New("http2: stream reset"), "")
	if got := p.errorDetailCounts["http2: stream reset"]; got != 1 {
		t.Fatalf("raw error detail count = %d, want 1", got)
	}
	if got := p.errorDetailSamples["http2: stream reset"]; got == "" {
		t.Fatal("raw error detail sample was not captured")
	}
	summary := p.closeAndSummary()
	if !strings.Contains(summary, `"http2: stream reset":1`) {
		t.Fatalf("summary missing raw error detail count: %s", summary)
	}
}

func TestAnswerEventsSortsOverlappingWaves(t *testing.T) {
	start := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	ready := []*student{{id: "a"}, {id: "b"}}
	events := answerEvents(ready, 2, start, 20*time.Second, 10*time.Second)
	if len(events) != 4 {
		t.Fatalf("events = %d, want 4", len(events))
	}
	wantOffsets := []time.Duration{0, 10 * time.Second, 20 * time.Second, 30 * time.Second}
	wantWaves := []int{0, 0, 1, 1}
	for i, job := range events {
		if got := job.target.Sub(start); got != wantOffsets[i] {
			t.Fatalf("event %d target offset = %s, want %s", i, got, wantOffsets[i])
		}
		if job.wave != wantWaves[i] {
			t.Fatalf("event %d wave = %d, want %d", i, job.wave, wantWaves[i])
		}
	}
}

func TestSanitizeErrorDetailRemovesAddresses(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want []string
		leak []string
	}{
		{
			name: "tcp reset pair",
			raw:  `Post "https://mathua-staging.fly.dev/api/study/answer": read tcp 192.168.1.16:49252->66.241.124.200:443: read: connection reset by peer`,
			want: []string{"read tcp <local>-><remote>: read: connection reset by peer"},
			leak: []string{"192.168.1.16", "49252", "66.241.124.200", ":443"},
		},
		{
			name: "dial ipv4",
			raw:  `Post "https://mathua-staging.fly.dev/api/study/answer": dial tcp 66.241.124.200:443: connect: cannot assign requested address`,
			want: []string{"dial tcp <addr>: connect: cannot assign requested address"},
			leak: []string{"66.241.124.200", ":443"},
		},
		{
			name: "dial ipv6",
			raw:  `dial tcp [2001:db8::1]:443: i/o timeout`,
			want: []string{"dial tcp <addr>: i/o timeout"},
			leak: []string{"2001:db8", ":443"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := sanitizeErrorDetail(tc.raw)
			for _, want := range tc.want {
				if !strings.Contains(got, want) {
					t.Fatalf("sanitized %q missing %q", got, want)
				}
			}
			for _, leak := range tc.leak {
				if strings.Contains(got, leak) {
					t.Fatalf("sanitized %q leaked %q", got, leak)
				}
			}
		})
	}
}

func TestCountingTransportCountsHTTPResponsesAndDials(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	rt := newCountingTransport(false, 4)
	resp, err := (&http.Client{Transport: rt, Timeout: time.Second}).Get(srv.URL)
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	summary := rt.summary()
	if summary["tcp_dial_attempts"] != 1 {
		t.Fatalf("tcp_dial_attempts = %d, want 1", summary["tcp_dial_attempts"])
	}
	if summary["tcp_dial_failures"] != 0 {
		t.Fatalf("tcp_dial_failures = %d, want 0", summary["tcp_dial_failures"])
	}
	if summary["http1_responses"]+summary["http2_responses"] != 1 {
		t.Fatalf("response counts = %v, want 1 total", summary)
	}
}

func TestNewCountingTransportHTTP1Mode(t *testing.T) {
	rt := newCountingTransport(true, 16)
	if rt.base.ForceAttemptHTTP2 {
		t.Fatal("HTTP/1.1 mode left HTTP/2 enabled")
	}
	if rt.base.TLSNextProto == nil {
		t.Fatal("HTTP/1.1 mode did not disable TLS next-proto protocols")
	}
	if rt.base.MaxConnsPerHost != 16 {
		t.Fatalf("MaxConnsPerHost = %d, want 16", rt.base.MaxConnsPerHost)
	}
	if rt.base.MaxIdleConnsPerHost != 16 || rt.base.MaxIdleConns != 16 {
		t.Fatalf("idle connection pool = %d/%d, want 16", rt.base.MaxIdleConns, rt.base.MaxIdleConnsPerHost)
	}
	if rt.base.IdleConnTimeout != 10*time.Minute {
		t.Fatalf("idle timeout = %s, want 10m", rt.base.IdleConnTimeout)
	}
}

func TestNewCountingTransportDefaultHTTP2Mode(t *testing.T) {
	rt := newCountingTransport(false, 32)
	if !rt.base.ForceAttemptHTTP2 {
		t.Fatal("default mode did not enable HTTP/2")
	}
	if rt.base.MaxConnsPerHost != 32 {
		t.Fatalf("MaxConnsPerHost = %d, want 32", rt.base.MaxConnsPerHost)
	}
	if rt.base.MaxIdleConnsPerHost != 32 || rt.base.IdleConnTimeout != 90*time.Second {
		t.Fatalf("HTTP/2 pool = %d/%s, want 32/90s", rt.base.MaxIdleConnsPerHost, rt.base.IdleConnTimeout)
	}
	if rt.base.HTTP2 != nil && rt.base.HTTP2.StrictMaxConcurrentRequests {
		t.Fatal("HTTP/2 mode must allow the bounded pool to add connections up to the cap")
	}
}

func TestHTTP2TransportBoundsConnectionsUnderConcurrency(t *testing.T) {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(10 * time.Millisecond)
		_, _ = w.Write([]byte("ok"))
	}))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()

	rt := newCountingTransport(false, 2)
	rt.base.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	client := &http.Client{Transport: rt, Timeout: 5 * time.Second}
	var wg sync.WaitGroup
	errs := make(chan error, 40)
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, err := client.Get(srv.URL)
			if err != nil {
				errs <- err
				return
			}
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				errs <- errors.New(resp.Status)
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("bounded HTTP/2 request failed: %v", err)
	}
	summary := rt.summary()
	if summary["http2_responses"] != 40 {
		t.Fatalf("http2_responses = %d, want 40", summary["http2_responses"])
	}
	if summary["tcp_dial_attempts"] > 2 {
		t.Fatalf("tcp_dial_attempts = %d, want at most 2", summary["tcp_dial_attempts"])
	}
}

func TestNewCountingTransportHTTP1OffersOnlyHTTP1ALPN(t *testing.T) {
	rt := newCountingTransport(true, 8)
	if rt.base.TLSClientConfig == nil {
		t.Fatal("HTTP/1.1 mode has no TLS config")
	}
	if got := strings.Join(rt.base.TLSClientConfig.NextProtos, ","); got != "http/1.1" {
		t.Fatalf("HTTP/1.1 mode ALPN protocols = %q, want http/1.1", got)
	}
}
