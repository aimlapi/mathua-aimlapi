// study_wave is a staging-only study answer load generator. It creates guest
// learners, prefetches practice batches of five, and sends staggered answer
// waves while recording per-phase and per-wave latency, target lag, statuses
// and sanitized error reasons. The -base-url host must contain "staging".
//
// Answers use HTTP/2 by default, as browsers do. -connections caps the
// client's TCP pool to the staging host, so the HTTP/2 transport multiplexes
// requests across a bounded number of connections instead of opening thousands
// and exhausting local ephemeral ports. Excess requests wait in the client
// pool when every connection reaches its stream limit. -answer-concurrency 0
// schedules each wave open-loop at its target time with no worker cap, so
// on-demand replicas see the arrival concurrency the scenario actually offers
// rather than the generator's closed-loop worker count.
//
// Example (staging only):
//
//	go run scripts/loadtest/study_wave.go \
//	  -base-url https://mathua-staging.fly.dev \
//	  -users 100000 -practice-count 5 -waves 2 -answer-concurrency 0
package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type student struct {
	id        string
	token     string
	questions []string
	answers   []string
}

type practiceResponse struct {
	Questions []struct {
		Question string `json:"question"`
	} `json:"questions"`
}

type guestResponse struct {
	Token     string `json:"token"`
	StudentID string `json:"student_id"`
}

type phaseStats struct {
	mu                 sync.Mutex
	success            int64
	failures           int64
	statusCounts       map[int]int64
	errorCounts        map[string]int64
	errorDetailCounts  map[string]int64
	errorDetailSamples map[string]string
	reasonCounts       map[string]int64
	reasonSamples      map[string]string
	durations          []time.Duration
	targetLag          []time.Duration
	firstStart         time.Time
	firstSuccess       time.Time
	lastFinish         time.Time
}

func newPhaseStats() *phaseStats {
	return &phaseStats{
		statusCounts:       make(map[int]int64),
		errorCounts:        make(map[string]int64),
		errorDetailCounts:  make(map[string]int64),
		errorDetailSamples: make(map[string]string),
		reasonCounts:       make(map[string]int64),
		reasonSamples:      make(map[string]string),
	}
}

func (p *phaseStats) record(target, start, finish time.Time, status int, err error) {
	p.recordWithReason(target, start, finish, status, err, "")
}

func (p *phaseStats) recordWithReason(target, start, finish time.Time, status int, err error, reason string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.firstStart.IsZero() || start.Before(p.firstStart) {
		p.firstStart = start
	}
	if p.lastFinish.IsZero() || finish.After(p.lastFinish) {
		p.lastFinish = finish
	}
	p.durations = append(p.durations, finish.Sub(start))
	if !target.IsZero() {
		p.targetLag = append(p.targetLag, finish.Sub(target))
	}
	if status != 0 {
		p.statusCounts[status]++
	}
	reason = cleanReason(reason)
	if reason != "" {
		if p.reasonCounts == nil {
			p.reasonCounts = make(map[string]int64)
		}
		if p.reasonSamples == nil {
			p.reasonSamples = make(map[string]string)
		}
		p.reasonCounts[reason]++
		if len(p.reasonSamples) < 12 {
			if _, exists := p.reasonSamples[reason]; !exists {
				p.reasonSamples[reason] = reason
			}
		}
	}
	if err == nil && status >= 200 && status < 300 {
		p.success++
		if p.firstSuccess.IsZero() || finish.Before(p.firstSuccess) {
			p.firstSuccess = finish
		}
		return
	}
	p.failures++
	key := "unknown"
	if err != nil {
		key = classifyError(err)
		detail := sanitizeErrorDetail(err.Error())
		if detail != "" {
			p.errorDetailCounts[detail]++
			if len(p.errorDetailSamples) < 12 {
				p.errorDetailSamples[detail] = detail
			}
		}
	} else {
		key = fmt.Sprintf("status_%d", status)
	}
	p.errorCounts[key]++
}

func classifyError(err error) string {
	if errors.Is(err, context.Canceled) {
		return "context_canceled"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "deadline_exceeded"
	}
	var uerr *url.Error
	if errors.As(err, &uerr) {
		if uerr.Timeout() {
			return "timeout"
		}
		msg := strings.ToLower(uerr.Err.Error())
		switch {
		case strings.Contains(msg, "connection refused"):
			return "connection_refused"
		case strings.Contains(msg, "connection reset"):
			return "connection_reset"
		case strings.Contains(msg, "eof"):
			return "eof"
		case strings.Contains(msg, "no such host"):
			return "dns"
		}
	}
	return "transport"
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(p/100*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

type phaseSummary struct {
	Success            int64             `json:"success"`
	Failures           int64             `json:"failures"`
	StatusCounts       map[string]int64  `json:"status_counts"`
	ErrorCounts        map[string]int64  `json:"error_counts"`
	ErrorDetailCounts  map[string]int64  `json:"error_detail_counts,omitempty"`
	ErrorDetailSamples map[string]string `json:"error_detail_samples,omitempty"`
	ReasonCounts       map[string]int64  `json:"reason_counts,omitempty"`
	ReasonSamples      map[string]string `json:"reason_samples,omitempty"`
	DurationP50MS      float64           `json:"duration_p50_ms"`
	DurationP95MS      float64           `json:"duration_p95_ms"`
	DurationP99MS      float64           `json:"duration_p99_ms"`
	TargetLagP50MS     float64           `json:"target_lag_p50_ms,omitempty"`
	TargetLagP95MS     float64           `json:"target_lag_p95_ms,omitempty"`
	TargetLagP99MS     float64           `json:"target_lag_p99_ms,omitempty"`
	FirstSuccessMS     float64           `json:"first_success_ms,omitempty"`
	ElapsedSeconds     float64           `json:"elapsed_seconds"`
	SuccessPerSec      float64           `json:"success_per_sec"`
	StartTime          string            `json:"start_time,omitempty"`
	LastFinishTime     string            `json:"last_finish_time,omitempty"`
}

func (p *phaseStats) closeAndSummary() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	statuses := make(map[string]int64, len(p.statusCounts))
	for k, v := range p.statusCounts {
		statuses[strconv.Itoa(k)] = v
	}
	errs := make(map[string]int64, len(p.errorCounts))
	for k, v := range p.errorCounts {
		errs[k] = v
	}
	reasons := make(map[string]int64, len(p.reasonCounts))
	for k, v := range p.reasonCounts {
		reasons[k] = v
	}
	samples := make(map[string]string, len(p.reasonSamples))
	for k, v := range p.reasonSamples {
		samples[k] = v
	}
	detailCounts := make(map[string]int64, len(p.errorDetailCounts))
	for k, v := range p.errorDetailCounts {
		detailCounts[k] = v
	}
	detailSamples := make(map[string]string, len(p.errorDetailSamples))
	for k, v := range p.errorDetailSamples {
		detailSamples[k] = v
	}
	sort.Slice(p.durations, func(i, j int) bool { return p.durations[i] < p.durations[j] })
	sort.Slice(p.targetLag, func(i, j int) bool { return p.targetLag[i] < p.targetLag[j] })
	elapsed := 0.0
	if !p.firstStart.IsZero() && !p.lastFinish.IsZero() {
		elapsed = p.lastFinish.Sub(p.firstStart).Seconds()
	}
	s := phaseSummary{
		Success:            p.success,
		Failures:           p.failures,
		StatusCounts:       statuses,
		ErrorCounts:        errs,
		ReasonCounts:       reasons,
		ReasonSamples:      samples,
		ErrorDetailCounts:  detailCounts,
		ErrorDetailSamples: detailSamples,
		DurationP50MS:      ms(percentile(p.durations, 50)),
		DurationP95MS:      ms(percentile(p.durations, 95)),
		DurationP99MS:      ms(percentile(p.durations, 99)),
		ElapsedSeconds:     round2(elapsed),
	}
	if len(p.targetLag) > 0 {
		s.TargetLagP50MS = ms(percentile(p.targetLag, 50))
		s.TargetLagP95MS = ms(percentile(p.targetLag, 95))
		s.TargetLagP99MS = ms(percentile(p.targetLag, 99))
	}
	if !p.firstStart.IsZero() && !p.firstSuccess.IsZero() {
		s.FirstSuccessMS = ms(p.firstSuccess.Sub(p.firstStart))
	}
	if elapsed > 0 {
		s.SuccessPerSec = round2(float64(p.success) / elapsed)
	}
	if !p.firstStart.IsZero() {
		s.StartTime = p.firstStart.UTC().Format(time.RFC3339Nano)
	}
	if !p.lastFinish.IsZero() {
		s.LastFinishTime = p.lastFinish.UTC().Format(time.RFC3339Nano)
	}
	b, _ := json.Marshal(s)
	return string(b)
}

func ms(d time.Duration) float64 { return math.Round(float64(d.Microseconds())/10) / 100 }
func round2(v float64) float64   { return math.Round(v*100) / 100 }

var (
	addressPairPattern = regexp.MustCompile(`(?:\[[0-9a-fA-F:]+\]|(?:\d{1,3}\.){3}\d{1,3}):\d+->(?:\[[0-9a-fA-F:]+\]|(?:\d{1,3}\.){3}\d{1,3}):\d+`)
	addressPortPattern = regexp.MustCompile(`(?:\[[0-9a-fA-F:]+\]|(?:\d{1,3}\.){3}\d{1,3}):\d+`)
	ipv4Pattern        = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
)

func sanitizeErrorDetail(raw string) string {
	raw = strings.Join(strings.Fields(raw), " ")
	raw = addressPairPattern.ReplaceAllString(raw, "<local>-><remote>")
	raw = addressPortPattern.ReplaceAllString(raw, "<addr>")
	raw = ipv4Pattern.ReplaceAllString(raw, "<addr>")
	return cleanReason(raw)
}

func cleanReason(raw string) string {
	raw = strings.Join(strings.Fields(raw), " ")
	if len(raw) > 180 {
		raw = raw[:180]
	}
	return raw
}

func readErrorReason(body io.ReadCloser) string {
	raw, _ := io.ReadAll(io.LimitReader(body, 4096))
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return ""
	}
	var envelope struct {
		Error   json.RawMessage `json:"error"`
		Message string          `json:"message"`
	}
	if err := json.Unmarshal(raw, &envelope); err == nil {
		var text string
		if len(envelope.Error) > 0 && json.Unmarshal(envelope.Error, &text) == nil && strings.TrimSpace(text) != "" {
			return cleanReason(text)
		}
		var nested struct {
			Message string `json:"message"`
		}
		if len(envelope.Error) > 0 && json.Unmarshal(envelope.Error, &nested) == nil && strings.TrimSpace(nested.Message) != "" {
			return cleanReason(nested.Message)
		}
		if strings.TrimSpace(envelope.Message) != "" {
			return cleanReason(envelope.Message)
		}
	}
	return cleanReason(string(raw))
}

type answerJob struct {
	student *student
	wave    int
	index   int
	target  time.Time
}

var arithmetic = regexp.MustCompile(`(\d+)\s*\+\s*(\d+)`)

func parseArithmetic(question string) (string, bool) {
	m := arithmetic.FindStringSubmatch(question)
	if len(m) != 3 {
		return "", false
	}
	a, err1 := strconv.Atoi(m[1])
	b, err2 := strconv.Atoi(m[2])
	if err1 != nil || err2 != nil {
		return "", false
	}
	return strconv.Itoa(a + b), true
}

func main() {
	baseURL := flag.String("base-url", "", "staging base URL (required; must contain 'staging')")
	users := flag.Int("users", 100000, "number of guest learners to create")
	practiceCount := flag.Int("practice-count", 5, "practice questions to prefetch per learner")
	createConc := flag.Int("create-concurrency", 300, "concurrent guest creations")
	practiceConc := flag.Int("practice-concurrency", 500, "concurrent practice prefetches")
	answerConc := flag.Int("answer-concurrency", 1500, "concurrent answer requests (0 = open loop)")
	waves := flag.Int("waves", 2, "answer waves per learner")
	waveInterval := flag.Duration("wave-interval", 20*time.Second, "time between answer wave starts")
	waveSpread := flag.Duration("wave-spread", 20*time.Second, "dispatch spread within each answer wave")
	timeout := flag.Duration("timeout", 30*time.Second, "per-request HTTP timeout")
	http1 := flag.Bool("http1", false, "force HTTP/1.1 connections instead of HTTP/2")
	maxConns := flag.Int("connections", 32, "maximum TCP connections to the staging host")
	outPath := flag.String("out", "", "optional JSON result path")
	runID := flag.String("run-id", time.Now().UTC().Format("0102T150405"), "unique run id prefix for submission ids")
	flag.Parse()

	if strings.TrimSpace(*baseURL) == "" {
		fmt.Fprintln(os.Stderr, "-base-url is required")
		os.Exit(2)
	}
	base := strings.TrimRight(strings.TrimSpace(*baseURL), "/")
	parsed, err := url.Parse(base)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		fmt.Fprintf(os.Stderr, "invalid base URL: %q\n", base)
		os.Exit(2)
	}
	if !strings.Contains(strings.ToLower(parsed.Host), "staging") {
		fmt.Fprintf(os.Stderr, "refusing non-staging host %q\n", parsed.Host)
		os.Exit(2)
	}
	if *users < 1 || *waves < 1 || *practiceCount < 1 || *practiceCount > 5 || *waves > *practiceCount || *createConc < 1 || *practiceConc < 1 || *answerConc < 0 || *maxConns < 1 {
		fmt.Fprintln(os.Stderr, "invalid concurrency/count flags")
		os.Exit(2)
	}

	transport := newCountingTransport(*http1, *maxConns)
	transportByPhase := make(map[string]map[string]int64)
	client := &http.Client{Transport: transport, Timeout: *timeout}
	runStarted := time.Now().UTC()
	fmt.Printf("study-wave starting base=%s users=%d practice_count=%d answer_conc=%d connections=%d waves=%d interval=%s spread=%s run_id=%s\n",
		base, *users, *practiceCount, *answerConc, *maxConns, *waves, *waveInterval, *waveSpread, *runID)

	// Phase 1: create guests.
	guestStats := newPhaseStats()
	students := make([]*student, *users)
	guestJobs := make(chan int)
	var guestWG sync.WaitGroup
	for i := 0; i < *createConc; i++ {
		guestWG.Add(1)
		go func() {
			defer guestWG.Done()
			for idx := range guestJobs {
				st := &student{}
				start := time.Now().UTC()
				status, reason, err := createGuest(client, base, st)
				finish := time.Now().UTC()
				guestStats.recordWithReason(time.Time{}, start, finish, status, err, reason)
				if err == nil && status >= 200 && status < 300 {
					students[idx] = st
				}
			}
		}()
	}
	for i := 0; i < *users; i++ {
		guestJobs <- i
	}
	close(guestJobs)
	guestWG.Wait()
	transportByPhase["guest_create"] = transport.summary()
	fmt.Printf("phase=guest_create summary=%s\n", guestStats.closeAndSummary())

	valid := make([]*student, 0, *users)
	for _, st := range students {
		if st != nil {
			valid = append(valid, st)
		}
	}
	if len(valid) == 0 {
		fmt.Fprintln(os.Stderr, "no guest learners created; aborting")
		os.Exit(1)
	}

	// Phase 2: prefetch practice anchors.
	practiceStats := newPhaseStats()
	practiceJobs := make(chan *student)
	var practiceWG sync.WaitGroup
	for i := 0; i < *practiceConc; i++ {
		practiceWG.Add(1)
		go func() {
			defer practiceWG.Done()
			for st := range practiceJobs {
				start := time.Now().UTC()
				status, err := prefetchPractice(client, base, st, *practiceCount)
				finish := time.Now().UTC()
				practiceStats.record(time.Time{}, start, finish, status, err)
			}
		}()
	}
	for _, st := range valid {
		practiceJobs <- st
	}
	close(practiceJobs)
	practiceWG.Wait()
	transportByPhase["practice_prefetch"] = transport.summary()
	fmt.Printf("phase=practice_prefetch summary=%s\n", practiceStats.closeAndSummary())

	ready := make([]*student, 0, len(valid))
	for _, st := range valid {
		if len(st.questions) >= *waves && len(st.questions) >= *practiceCount {
			ready = append(ready, st)
		}
	}
	fmt.Printf("ready_learners=%d created=%d prefetched=%d\n", len(ready), len(valid), len(ready))
	if len(ready) == 0 {
		fmt.Fprintln(os.Stderr, "no learners have prefetched questions; aborting")
		os.Exit(1)
	}

	// Phase 3: staggered answer waves.
	answerStats := newPhaseStats()
	waveStats := make([]*phaseStats, *waves)
	for wave := 0; wave < *waves; wave++ {
		waveStats[wave] = newPhaseStats()
	}
	waveStart := time.Now().UTC().Truncate(time.Second).Add(time.Second)
	events := answerEvents(ready, *waves, waveStart, *waveInterval, *waveSpread)
	total := len(events)
	submitJob := func(job answerJob) {
		if now := time.Now(); job.target.After(now) {
			time.Sleep(time.Until(job.target))
		}
		start := time.Now().UTC()
		status, reason, err := submitAnswer(client, base, job.student, job.wave, *runID, time.Since(job.target))
		finish := time.Now().UTC()
		answerStats.recordWithReason(job.target, start, finish, status, err, reason)
		waveStats[job.wave].recordWithReason(job.target, start, finish, status, err, reason)
	}
	var answerWG sync.WaitGroup
	if *answerConc == 0 {
		// Open-loop: every answer starts at its scheduled target without a
		// worker cap, so the offered arrival rate can wake the full replica
		// ceiling instead of queueing behind a fixed concurrency limit.
		for _, job := range events {
			if now := time.Now(); job.target.After(now) {
				time.Sleep(time.Until(job.target))
			}
			answerWG.Add(1)
			go func(job answerJob) {
				defer answerWG.Done()
				submitJob(job)
			}(job)
		}
		answerWG.Wait()
	} else {
		jobs := make(chan answerJob, *answerConc*4)
		for i := 0; i < *answerConc; i++ {
			answerWG.Add(1)
			go func() {
				defer answerWG.Done()
				for job := range jobs {
					submitJob(job)
				}
			}()
		}
		for _, job := range events {
			jobs <- job
		}
		close(jobs)
		answerWG.Wait()
	}
	transportByPhase["study_answer"] = transport.summary()
	waveSummaries := make([]json.RawMessage, 0, *waves)
	for wave := 0; wave < *waves; wave++ {
		waveSummaries = append(waveSummaries, json.RawMessage(waveStats[wave].closeAndSummary()))
	}
	studyAnswerSummary := answerStats.closeAndSummary()
	fmt.Printf("phase=study_answer summary=%s\n", studyAnswerSummary)
	for wave, raw := range waveSummaries {
		fmt.Printf("phase=study_answer wave=%d summary=%s\n", wave, string(raw))
	}
	fmt.Printf("completed total_answer_requests=%d wall_seconds=%.2f\n", total, time.Since(runStarted).Seconds())

	summary := map[string]any{
		"base_url":           base,
		"run_id":             *runID,
		"started_at":         runStarted.Format(time.RFC3339),
		"finished_at":        time.Now().UTC().Format(time.RFC3339),
		"users_requested":    *users,
		"created":            len(valid),
		"ready":              len(ready),
		"waves":              *waves,
		"practice_count":     *practiceCount,
		"wave_interval":      waveInterval.String(),
		"wave_spread":        waveSpread.String(),
		"answer_concurrency": *answerConc,
		"max_connections":    *maxConns,
		"transport":          transport.summary(),
		"transport_by_phase": transportByPhase,
		"answer_mode": func() string {
			if *answerConc == 0 {
				return "open_loop"
			}
			return "closed_loop"
		}(),
		"guest_create":         json.RawMessage(guestStats.closeAndSummary()),
		"practice_prefetch":    json.RawMessage(practiceStats.closeAndSummary()),
		"study_answer":         json.RawMessage(studyAnswerSummary),
		"study_answer_by_wave": waveSummaries,
	}
	raw, _ := json.MarshalIndent(summary, "", "  ")
	if *outPath != "" {
		if err := os.WriteFile(*outPath, raw, 0o600); err != nil {
			fmt.Fprintf(os.Stderr, "write result: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("result_json=%s\n", *outPath)
	}
}

func answerEvents(ready []*student, waves int, waveStart time.Time, waveInterval, waveSpread time.Duration) []answerJob {
	events := make([]answerJob, 0, waves*len(ready))
	for wave := 0; wave < waves; wave++ {
		for i, st := range ready {
			offset := time.Duration(0)
			if len(ready) > 1 && waveSpread > 0 {
				offset = time.Duration(float64(waveSpread) * (float64(i) / float64(len(ready)-1)))
			}
			events = append(events, answerJob{
				student: st,
				wave:    wave,
				index:   i,
				target:  waveStart.Add(time.Duration(wave)*waveInterval + offset),
			})
		}
	}
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].target.Equal(events[j].target) {
			if events[i].wave == events[j].wave {
				return events[i].index < events[j].index
			}
			return events[i].wave < events[j].wave
		}
		return events[i].target.Before(events[j].target)
	})
	return events
}

type transportMetrics struct {
	tcpDials        atomic.Int64
	tcpDialFailures atomic.Int64
	http2Responses  atomic.Int64
	http1Responses  atomic.Int64
}

type countingTransport struct {
	base    *http.Transport
	metrics *transportMetrics
}

func newCountingTransport(http1 bool, maxConns int) *countingTransport {
	if maxConns < 1 {
		maxConns = 32
	}
	base := &http.Transport{}
	if dt, ok := http.DefaultTransport.(*http.Transport); ok {
		base = dt.Clone()
	}
	base.MaxConnsPerHost = maxConns
	maxIdle, idleTimeout := maxConns, 90*time.Second
	base.ForceAttemptHTTP2 = !http1
	if http1 {
		base.ForceAttemptHTTP2 = false
		base.TLSNextProto = map[string]func(string, *tls.Conn) http.RoundTripper{}
		tlsConfig := &tls.Config{}
		if base.TLSClientConfig != nil {
			tlsConfig = base.TLSClientConfig.Clone()
		}
		tlsConfig.NextProtos = []string{"http/1.1"}
		base.TLSClientConfig = tlsConfig
		idleTimeout = 10 * time.Minute
	}
	base.MaxIdleConns = maxIdle
	base.MaxIdleConnsPerHost = maxIdle
	base.IdleConnTimeout = idleTimeout
	metrics := &transportMetrics{}
	dial := base.DialContext
	if dial == nil {
		dial = (&net.Dialer{}).DialContext
	}
	base.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		metrics.tcpDials.Add(1)
		conn, err := dial(ctx, network, addr)
		if err != nil {
			metrics.tcpDialFailures.Add(1)
		}
		return conn, err
	}
	return &countingTransport{base: base, metrics: metrics}
}

func (t *countingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if err == nil && resp != nil {
		if resp.ProtoMajor == 2 {
			t.metrics.http2Responses.Add(1)
		} else {
			t.metrics.http1Responses.Add(1)
		}
	}
	return resp, err
}

func (t *countingTransport) summary() map[string]int64 {
	return map[string]int64{
		"tcp_dial_attempts": t.metrics.tcpDials.Load(),
		"tcp_dial_failures": t.metrics.tcpDialFailures.Load(),
		"http2_responses":   t.metrics.http2Responses.Load(),
		"http1_responses":   t.metrics.http1Responses.Load(),
	}
}

func createGuest(client *http.Client, base string, st *student) (int, string, error) {
	body := strings.NewReader(`{"name":"Load Learner"}`)
	req, err := http.NewRequest(http.MethodPost, base+"/api/auth/guest", body)
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if readErr != nil {
		return resp.StatusCode, "", readErr
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, readErrorReason(io.NopCloser(bytes.NewReader(raw))), nil
	}
	var out guestResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return resp.StatusCode, "", fmt.Errorf("decode guest: %w", err)
	}
	if strings.TrimSpace(out.Token) == "" || strings.TrimSpace(out.StudentID) == "" {
		return resp.StatusCode, "", errors.New("guest response missing token or student_id")
	}
	st.token = out.Token
	st.id = out.StudentID
	return resp.StatusCode, "", nil
}

func prefetchPractice(client *http.Client, base string, st *student, count int) (int, error) {
	u := fmt.Sprintf("%s/api/lessons/arith.add.single/practice?count=%d", base, count)
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+st.token)
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if readErr != nil {
		return resp.StatusCode, readErr
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, nil
	}
	var out practiceResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return resp.StatusCode, fmt.Errorf("decode practice: %w", err)
	}
	if len(out.Questions) < count {
		return resp.StatusCode, errors.New("practice response has too few questions")
	}
	questions := make([]string, 0, count)
	answers := make([]string, 0, count)
	for _, q := range out.Questions {
		answer, ok := parseArithmetic(q.Question)
		if !ok {
			return resp.StatusCode, errors.New("could not parse arithmetic question")
		}
		questions = append(questions, q.Question)
		answers = append(answers, answer)
	}
	st.questions = questions
	st.answers = answers
	return resp.StatusCode, nil
}

func submitAnswer(client *http.Client, base string, st *student, wave int, runID string, _ time.Duration) (int, string, error) {
	if wave >= len(st.questions) {
		return 0, "", errors.New("missing prefetched question for wave")
	}
	payload := struct {
		ConceptID    string  `json:"concept_id"`
		Answer       string  `json:"answer"`
		Elapsed      float64 `json:"elapsed"`
		StudentID    string  `json:"student_id"`
		Question     string  `json:"question"`
		SubmissionID string  `json:"submission_id"`
	}{
		ConceptID:    "arith.add.single",
		Answer:       st.answers[wave],
		Elapsed:      3.5,
		StudentID:    st.id,
		Question:     st.questions[wave],
		SubmissionID: fmt.Sprintf("loadtest-%s-%s-w%d", runID, st.id, wave),
	}
	rawBody, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, base+"/api/study/answer", bytes.NewReader(rawBody))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+st.token)
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, readErrorReason(resp.Body), nil
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	return resp.StatusCode, "", nil
}
