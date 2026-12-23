package leanverify

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	lspInitTimeout         = 30 * time.Second
	lspInitStdJobTimeout   = 5 * time.Second
	lspMathlibJobTimeout   = 12 * time.Second
	lspMaxWorkersInitStd   = 2
	lspMaxWorkersMathlib   = 1
	lspWorkspaceRootURI    = "file:///tmp"
	lspStdoutMessageBuffer = 256
)

var (
	lspWorkerCounter   atomic.Int64
	startLSPWorkerHook = startLSPWorker
)

type lspPool struct {
	profile string
	sem     chan struct{}
	mu      sync.Mutex
	idle    []*lspWorker
}

func newLSPPool(profile string, maxWorkers int) *lspPool {
	if maxWorkers < 1 {
		maxWorkers = 1
	}
	return &lspPool{profile: profile, sem: make(chan struct{}, maxWorkers)}
}

func (p *lspPool) acquire(ctx context.Context, v *LocalVerifier) (*lspWorker, error) {
	select {
	case p.sem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	for {
		p.mu.Lock()
		if n := len(p.idle); n > 0 {
			w := p.idle[n-1]
			p.idle = p.idle[:n-1]
			p.mu.Unlock()
			if w.alive.Load() {
				return w, nil
			}
			w.Close()
			continue
		}
		p.mu.Unlock()
		break
	}
	w, err := startLSPWorkerHook(ctx, v, p.profile)
	if err != nil {
		<-p.sem
		return nil, err
	}
	return w, nil
}

func (p *lspPool) release(w *lspWorker, healthy bool) {
	if w != nil {
		if healthy && w.alive.Load() {
			p.mu.Lock()
			p.idle = append(p.idle, w)
			p.mu.Unlock()
		} else {
			w.Close()
		}
	}
	<-p.sem
}

type lspJob struct {
	ctx           context.Context
	source        string
	bodyStartLine int
	bodyLines     int
	cursorLine    int
	cursorColumn  int
	result        chan lspJobResult
}

type lspJobResult struct {
	diagnostics []Diagnostic
	cursorGoals []Goal
	err         error
	fatal       bool
}

type lspWorker struct {
	id          int64
	verifier    *LocalVerifier
	profile     string
	useMathlib  bool
	memoryLimit int

	jobs   chan lspJob
	msgs   chan map[string]any
	stopCh chan struct{}

	alive     atomic.Bool
	closeOnce sync.Once

	procMu sync.Mutex
	cmd    *exec.Cmd

	stdin  io.WriteCloser
	stdout io.ReadCloser
	stderr *limitedBuffer

	nextRequestID int
	uri           string
	version       int
	opened        bool
	currentSource string
}

func startLSPWorker(ctx context.Context, v *LocalVerifier, profile string) (*lspWorker, error) {
	id := lspWorkerCounter.Add(1)
	uri := fmt.Sprintf("file:///tmp/mathua-lsp-%d-%d.lean", os.Getpid(), id)
	w := &lspWorker{
		id:          id,
		verifier:    v,
		profile:     profile,
		useMathlib:  profile == ProfileMathlib,
		memoryLimit: lspMemoryLimitMB(v.memoryMB, profile == ProfileMathlib),
		jobs:        make(chan lspJob, 1),
		msgs:        make(chan map[string]any, lspStdoutMessageBuffer),
		stopCh:      make(chan struct{}),
		uri:         uri,
		stderr:      &limitedBuffer{cap: maxOutputBytes},
	}

	initCtx, cancel := context.WithTimeout(ctx, lspInitTimeout)
	defer cancel()
	ready := make(chan error, 1)
	go w.run(initCtx, ready)
	select {
	case err := <-ready:
		if err != nil {
			w.Close()
			return nil, err
		}
		return w, nil
	case <-initCtx.Done():
		w.Close()
		return nil, fmt.Errorf("Lean 4 LSP worker initialization timed out: %w", initCtx.Err())
	}
}

func lspMemoryLimitMB(base int, mathlib bool) int {
	limit := base * 2
	if limit < 1024 {
		limit = 1024
	}
	if mathlib && limit < 4096 {
		limit = 4096
	}
	return limit
}

func (w *lspWorker) run(initCtx context.Context, ready chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := w.spawn(); err != nil {
		ready <- err
		return
	}
	if err := w.initialize(initCtx); err != nil {
		w.killProcess()
		ready <- err
		return
	}
	w.alive.Store(true)
	ready <- nil

	for {
		select {
		case <-w.stopCh:
			w.killProcess()
			return
		case msg, ok := <-w.msgs:
			if !ok {
				w.alive.Store(false)
				w.killProcess()
				return
			}
			w.handleIdleMessage(msg)
		case job, ok := <-w.jobs:
			if !ok {
				w.killProcess()
				return
			}
			res := w.handleJob(job)
			job.result <- res
			if res.fatal {
				w.alive.Store(false)
				w.killProcess()
				return
			}
		}
	}
}

func (w *lspWorker) spawn() error {
	v := w.verifier
	memMB := v.memoryMB
	if w.useMathlib && memMB < mathlibMinMemoryMB {
		memMB = mathlibMinMemoryMB
	}
	leanArgs := []string{"--server", "-M", strconv.Itoa(memMB)}
	var cmd *exec.Cmd
	if v.usingBwrap {
		cmd = exec.Command(v.bwrapBin, v.buildBwrapArgs(leanArgs, w.useMathlib)...)
	} else {
		cmd = exec.Command(v.leanBin, leanArgs...)
		env := []string{"PATH=/usr/bin:/bin", "HOME=/tmp", "TZ=UTC"}
		if w.useMathlib && v.mathlibLeanPath != "" {
			env = append(env, "LEAN_PATH="+v.mathlibLeanPath)
		}
		cmd.Env = env
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Stderr = w.stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("Lean 4 LSP stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return fmt.Errorf("Lean 4 LSP stdout pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		return fmt.Errorf("start Lean 4 LSP worker: %w", err)
	}
	w.procMu.Lock()
	w.cmd = cmd
	w.procMu.Unlock()
	w.stdin = stdin
	w.stdout = stdout
	go func() {
		_ = cmd.Wait()
	}()
	go w.readLoop(stdout)
	return nil
}

func (w *lspWorker) readLoop(r io.Reader) {
	defer close(w.msgs)
	br := bufio.NewReaderSize(r, 64<<10)
	for {
		contentLength := -1
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			trimmed := strings.TrimRight(line, "\r\n")
			if trimmed == "" {
				break
			}
			if strings.HasPrefix(strings.ToLower(trimmed), "content-length:") {
				raw := strings.TrimSpace(trimmed[len("content-length:"):])
				n, err := strconv.Atoi(raw)
				if err != nil || n < 0 || n > 8<<20 {
					return
				}
				contentLength = n
			}
		}
		if contentLength < 0 {
			return
		}
		body := make([]byte, contentLength)
		if _, err := io.ReadFull(br, body); err != nil {
			return
		}
		var msg map[string]any
		if err := json.Unmarshal(body, &msg); err != nil {
			continue
		}
		select {
		case w.msgs <- msg:
		case <-w.stopCh:
			return
		}
	}
}

func (w *lspWorker) send(payload map[string]any) error {
	if w.stdin == nil {
		return errors.New("Lean 4 LSP worker is not running")
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(body))
	_, err = w.stdin.Write(append([]byte(header), body...))
	return err
}

func (w *lspWorker) nextID() int {
	w.nextRequestID++
	return w.nextRequestID
}

func (w *lspWorker) sendRequest(method string, params any) (int, error) {
	id := w.nextID()
	return id, w.send(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
		"params":  params,
	})
}

func (w *lspWorker) sendNotification(method string, params any) error {
	return w.send(map[string]any{
		"jsonrpc": "2.0",
		"method":  method,
		"params":  params,
	})
}

func lspIDEquals(v any, id int) bool {
	switch n := v.(type) {
	case float64:
		return int(n) == id
	case int:
		return n == id
	case int64:
		return int(n) == id
	}
	return false
}

type lspDiagnostic struct {
	Range struct {
		Start struct {
			Line      int `json:"line"`
			Character int `json:"character"`
		} `json:"start"`
	} `json:"range"`
	Severity int    `json:"severity"`
	Message  string `json:"message"`
}

func (w *lspWorker) replyServerRequest(msg map[string]any) {
	if _, ok := msg["method"]; !ok {
		return
	}
	if _, hasID := msg["id"]; !hasID {
		return
	}
	_ = w.send(map[string]any{
		"jsonrpc": "2.0",
		"id":      msg["id"],
		"result":  nil,
	})
}

func (w *lspWorker) handleIdleMessage(msg map[string]any) {
	w.replyServerRequest(msg)
}

func (w *lspWorker) waitForResponse(
	ctx context.Context,
	id int,
	uri string,
	version int,
	captured *[]lspDiagnostic,
	sawPublish *bool,
) (map[string]any, error) {
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-w.stopCh:
			return nil, errors.New("Lean 4 LSP worker closed")
		case msg, ok := <-w.msgs:
			if !ok {
				return nil, errors.New("Lean 4 LSP worker exited")
			}
			if method, hasMethod := msg["method"].(string); hasMethod {
				if _, hasID := msg["id"]; hasID {
					w.replyServerRequest(msg)
					continue
				}
				if method == "textDocument/publishDiagnostics" && captured != nil {
					if params, ok := msg["params"].(map[string]any); ok {
						if u, _ := params["uri"].(string); u == uri {
							if rawVersion, ok := params["version"]; ok {
								if lspIDEquals(rawVersion, version) {
									if rawDiags, ok := params["diagnostics"]; ok {
										var diags []lspDiagnostic
										if b, err := json.Marshal(rawDiags); err == nil && json.Unmarshal(b, &diags) == nil {
											*captured = diags
											*sawPublish = true
										}
									}
								}
							}
						}
					}
				}
				continue
			}
			if lspIDEquals(msg["id"], id) {
				return msg, nil
			}
		}
	}
}

func rpcErrorMessage(resp map[string]any) (int, string, bool) {
	raw, ok := resp["error"]
	if !ok || raw == nil {
		return 0, "", false
	}
	m, ok := raw.(map[string]any)
	if !ok {
		return 0, fmt.Sprint(raw), true
	}
	code := 0
	if f, ok := m["code"].(float64); ok {
		code = int(f)
	}
	msg, _ := m["message"].(string)
	return code, msg, true
}

func (w *lspWorker) initialize(ctx context.Context) error {
	id, err := w.sendRequest("initialize", map[string]any{
		"processId":    nil,
		"rootUri":      lspWorkspaceRootURI,
		"capabilities": map[string]any{},
	})
	if err != nil {
		return err
	}
	resp, err := w.waitForResponse(ctx, id, "", 0, nil, nil)
	if err != nil {
		return fmt.Errorf("Lean 4 LSP initialize: %w", err)
	}
	if _, msg, hasErr := rpcErrorMessage(resp); hasErr {
		return fmt.Errorf("Lean 4 LSP initialize error: %s", msg)
	}
	if err := w.sendNotification("initialized", map[string]any{}); err != nil {
		return err
	}
	return nil
}

func (w *lspWorker) syncDiagnostics(ctx context.Context) ([]lspDiagnostic, error) {
	if !w.opened {
		w.version = 1
		if err := w.sendNotification("textDocument/didOpen", map[string]any{
			"textDocument": map[string]any{
				"uri":        w.uri,
				"languageId": "lean4",
				"version":    w.version,
				"text":       w.currentSource,
			},
		}); err != nil {
			return nil, err
		}
		w.opened = true
	} else {
		w.version++
		if err := w.sendNotification("textDocument/didChange", map[string]any{
			"textDocument":   map[string]any{"uri": w.uri, "version": w.version},
			"contentChanges": []map[string]any{{"text": w.currentSource}},
		}); err != nil {
			return nil, err
		}
	}
	reqID, err := w.sendRequest("textDocument/waitForDiagnostics", map[string]any{
		"uri":     w.uri,
		"version": w.version,
	})
	if err != nil {
		return nil, err
	}
	var captured []lspDiagnostic
	sawPublish := false
	resp, err := w.waitForResponse(ctx, reqID, w.uri, w.version, &captured, &sawPublish)
	if err != nil {
		return nil, err
	}
	if _, msg, hasErr := rpcErrorMessage(resp); hasErr {
		return nil, fmt.Errorf("waitForDiagnostics error: %s", msg)
	}
	if sawPublish {
		return captured, nil
	}
	if result, ok := resp["result"]; ok && result != nil {
		if b, err := json.Marshal(result); err == nil {
			var diags []lspDiagnostic
			if json.Unmarshal(b, &diags) == nil {
				return diags, nil
			}
			var wrapper struct {
				Diagnostics []lspDiagnostic `json:"diagnostics"`
			}
			if json.Unmarshal(b, &wrapper) == nil {
				return wrapper.Diagnostics, nil
			}
		}
	}
	return captured, nil
}

func (w *lspWorker) plainGoal(ctx context.Context, line, character int) ([]Goal, error) {
	id, err := w.sendRequest("$/lean/plainGoal", map[string]any{
		"textDocument": map[string]any{"uri": w.uri},
		"position":     map[string]any{"line": line, "character": character},
	})
	if err != nil {
		return nil, err
	}
	resp, err := w.waitForResponse(ctx, id, "", 0, nil, nil)
	if err != nil {
		return nil, err
	}
	if code, _, hasErr := rpcErrorMessage(resp); hasErr {
		if code == -32601 {
			return nil, nil
		}
		return nil, errors.New("plainGoal request failed")
	}
	result, ok := resp["result"].(map[string]any)
	if !ok {
		return nil, nil
	}
	rawGoals, _ := result["goals"].([]any)
	out := make([]Goal, 0, len(rawGoals))
	for _, raw := range rawGoals {
		text, ok := raw.(string)
		if !ok {
			continue
		}
		if g, ok := parseGoalText(text); ok {
			out = append(out, g)
		}
	}
	return out, nil
}

func parseGoalText(text string) (Goal, bool) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var hyps []string
	var targetLines []string
	inTarget := false
	for _, raw := range lines {
		trimmed := strings.TrimSpace(raw)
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
	if len(targetLines) == 0 {
		return Goal{}, false
	}
	return Goal{Hypotheses: hyps, Target: strings.Join(targetLines, " ")}, true
}

func mapLSPDiagnostics(lspDiags []lspDiagnostic, bodyStartLine, bodyLines int) []Diagnostic {
	out := make([]Diagnostic, 0, len(lspDiags))
	for _, d := range lspDiags {
		line := d.Range.Start.Line + 1 - bodyStartLine + 1
		if line < 1 {
			line = 1
		}
		if bodyLines > 0 && line > bodyLines {
			line = bodyLines
		}
		col := d.Range.Start.Character - 1
		if col < 1 {
			col = 1
		}
		severity := "info"
		switch d.Severity {
		case 1:
			severity = "error"
		case 2:
			severity = "warning"
		}
		out = append(out, Diagnostic{
			Line:     line,
			Column:   col,
			Severity: severity,
			Message:  d.Message,
		})
	}
	return out
}

func (w *lspWorker) handleJob(job lspJob) lspJobResult {
	w.currentSource = job.source
	diags, err := w.syncDiagnostics(job.ctx)
	if err != nil {
		return lspJobResult{err: err, fatal: true}
	}
	mapped := mapLSPDiagnostics(diags, job.bodyStartLine, job.bodyLines)
	var cursorGoals []Goal
	if job.cursorLine > 0 {
		cursorLine := job.cursorLine
		if cursorLine > job.bodyLines {
			cursorLine = job.bodyLines
		}
		if cursorLine < 1 {
			cursorLine = 1
		}
		cursorColumn := job.cursorColumn
		if cursorColumn < 1 {
			cursorColumn = 1
		}
		lspLine := job.bodyStartLine - 1 + cursorLine - 1
		lspColumn := 2 + cursorColumn - 1
		goals, goalErr := w.plainGoal(job.ctx, lspLine, lspColumn)
		if goalErr != nil {
			return lspJobResult{err: goalErr, fatal: true}
		}
		cursorGoals = goals
	}
	return lspJobResult{diagnostics: mapped, cursorGoals: cursorGoals}
}

func (w *lspWorker) check(ctx context.Context, source string, bodyStartLine, bodyLines, cursorLine, cursorColumn int) ([]Diagnostic, []Goal, error) {
	resultCh := make(chan lspJobResult, 1)
	job := lspJob{
		ctx:           ctx,
		source:        source,
		bodyStartLine: bodyStartLine,
		bodyLines:     bodyLines,
		cursorLine:    cursorLine,
		cursorColumn:  cursorColumn,
		result:        resultCh,
	}
	select {
	case w.jobs <- job:
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	case <-w.stopCh:
		return nil, nil, errors.New("Lean 4 LSP worker closed")
	}
	select {
	case res := <-resultCh:
		return res.diagnostics, res.cursorGoals, res.err
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	case <-w.stopCh:
		return nil, nil, errors.New("Lean 4 LSP worker closed")
	}
}

func (w *lspWorker) Close() {
	w.closeOnce.Do(func() {
		close(w.stopCh)
		w.killProcess()
	})
}

func (w *lspWorker) killProcess() {
	w.procMu.Lock()
	cmd := w.cmd
	w.procMu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}

func (w *lspWorker) pid() int {
	w.procMu.Lock()
	defer w.procMu.Unlock()
	if w.cmd != nil && w.cmd.Process != nil {
		return w.cmd.Process.Pid
	}
	return 0
}

func (w *lspWorker) exceedsMemory() bool {
	if w.memoryLimit <= 0 {
		return false
	}
	pid := w.pid()
	if pid <= 0 {
		return false
	}
	return processTreeRSSMB(pid) > w.memoryLimit
}

func processTreeRSSMB(root int) int {
	children := map[int][]int{}
	rssKB := map[int]int{}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		data, err := os.ReadFile("/proc/" + entry.Name() + "/status")
		if err != nil {
			continue
		}
		ppid := 0
		rss := 0
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "PPid:") {
				ppid, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "PPid:")))
			} else if strings.HasPrefix(line, "VmRSS:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					rss, _ = strconv.Atoi(fields[1])
				}
			}
		}
		children[ppid] = append(children[ppid], pid)
		rssKB[pid] = rss
	}
	total := 0
	stack := []int{root}
	seen := map[int]bool{}
	for len(stack) > 0 {
		pid := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[pid] {
			continue
		}
		seen[pid] = true
		total += rssKB[pid]
		stack = append(stack, children[pid]...)
	}
	return total / 1024
}

// CheckGoalAtCursor inspects an in-progress proof with a warm Bubblewrap-isolated
// lean --server LSP worker to return the tactic state at the learner's cursor.
// It falls back transparently to the stateless verifier when the LSP worker is
// unavailable. Final grading always uses Verify.
func (v *LocalVerifier) CheckGoalAtCursor(ctx context.Context, req Request) Result {
	if req.CursorLine <= 0 {
		return v.Verify(ctx, req)
	}
	start := time.Now()
	source, bodyStartLine, err := AssembleSource(req)
	if err != nil {
		v.rejectedTotal.Add(1)
		diags := []Diagnostic{{Line: 1, Column: 1, Severity: "error", Message: err.Error()}}
		statusCat, envHint, enriched := ClassifyDiagnostics(req.Profile, req.Body, diags, nil, false)
		return Result{
			Verified:        false,
			StatusCategory:  statusCat,
			EnvironmentHint: envHint,
			Feedback:        err.Error(),
			Diagnostics:     enriched,
			ElapsedMs:       time.Since(start).Milliseconds(),
		}
	}
	if err := v.probe(); err != nil {
		v.unavailableTotal.Add(1)
		return Result{
			Verified:    false,
			Unavailable: true,
			Feedback:    "Lean 4 verifier is temporarily unavailable.",
			ElapsedMs:   time.Since(start).Milliseconds(),
		}
	}
	useMathlib := req.Profile == ProfileMathlib
	if useMathlib && !v.mathlibReady {
		v.unavailableTotal.Add(1)
		return Result{
			Verified:    false,
			Unavailable: true,
			Feedback:    "Mathlib 4 verification environment is not configured on this server; no attempt was penalized.",
			ElapsedMs:   time.Since(start).Milliseconds(),
		}
	}
	profile := req.Profile
	if profile == "" {
		profile = ProfileInitStd
	}
	jobTimeout := lspInitStdJobTimeout
	if useMathlib {
		jobTimeout = lspMathlibJobTimeout
	}
	lspCtx, cancel := context.WithTimeout(ctx, jobTimeout)
	defer cancel()
	pool := v.lspPoolFor(profile)
	worker, err := pool.acquire(lspCtx, v)
	if err != nil {
		// LSP unavailable: clean stateless fallback.
		return v.Verify(ctx, req)
	}
	bodyLines := len(strings.Split(strings.ReplaceAll(req.Body, "\r\n", "\n"), "\n"))
	diags, cursorGoals, checkErr := worker.check(lspCtx, source, bodyStartLine, bodyLines, req.CursorLine, req.CursorColumn)
	healthy := checkErr == nil && !worker.exceedsMemory()
	pool.release(worker, healthy)
	if checkErr != nil {
		return v.Verify(ctx, req)
	}
	hasError := false
	for _, d := range diags {
		if d.Severity == "error" {
			hasError = true
			break
		}
	}
	if !hasError {
		// No diagnostics errors do not replace the authoritative kernel replay.
		res := v.Verify(ctx, req)
		res.CursorGoals = cursorGoals
		if res.ElapsedMs == 0 {
			res.ElapsedMs = time.Since(start).Milliseconds()
		}
		return res
	}
	dur := time.Since(start)
	v.totalDurationNanos.Add(uint64(dur.Nanoseconds()))
	v.rejectedTotal.Add(1)
	var remainingGoals []Goal
	for _, d := range diags {
		if strings.Contains(d.Message, "unsolved goals") {
			remainingGoals = append(remainingGoals, parseUnsolvedGoals(d.Message)...)
		}
	}
	goalsForClassify := remainingGoals
	if len(goalsForClassify) == 0 {
		goalsForClassify = cursorGoals
	}
	statusCat, envHint, enriched := ClassifyDiagnostics(req.Profile, req.Body, diags, goalsForClassify, false)
	feedback := "The proof does not verify yet. Review the Lean 4 diagnostics and remaining goals."
	if envHint != "" {
		feedback = envHint
	} else if len(enriched) > 0 {
		first := strings.SplitN(enriched[0].Message, "\n", 2)[0]
		if len(first) > 160 {
			first = first[:157] + "..."
		}
		feedback = fmt.Sprintf("Line %d: %s", enriched[0].Line, first)
	}
	return Result{
		Verified:        false,
		StatusCategory:  statusCat,
		EnvironmentHint: envHint,
		Feedback:        feedback,
		Diagnostics:     enriched,
		Goals:           remainingGoals,
		CursorGoals:     cursorGoals,
		ElapsedMs:       dur.Milliseconds(),
	}
}
