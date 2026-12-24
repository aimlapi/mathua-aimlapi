package leanverify

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	defaultMaxWorkers     = 4
	defaultQueueTimeout   = 3 * time.Second
	defaultExecTimeout    = 8 * time.Second
	mathlibMinExecTimeout = 30 * time.Second
	defaultLeanMemoryMB   = 1024
	mathlibMinMemoryMB    = 2048
	defaultLeanStackKB    = 100000
	maxOutputBytes        = 64 << 10
)

// LocalConfig tunes a local Bubblewrap-isolated Lean 4 verifier.
type LocalConfig struct {
	LeanBin          string
	BwrapBin         string
	MathlibDir       string
	MaxWorkers       int
	QueueTimeout     time.Duration
	ExecTimeout      time.Duration
	MemoryMB         int
	AllowUnsandboxed bool
}

// LocalVerifier runs stateless, Bubblewrap-isolated `lean --stdin` checks with
// bounded concurrency, thread-pinned process-group cleanup and ADR-006
// Unavailable reporting whenever the runtime or sandbox cannot execute.
type LocalVerifier struct {
	leanBin          string
	leanPrefix       string
	bwrapBin         string
	mathlibDir       string
	mathlibLakeDir   string
	mathlibLeanPath  string
	mathlibReady     bool
	allowUnsandboxed bool
	queueTimeout     time.Duration
	execTimeout      time.Duration
	memoryMB         int

	sem                chan struct{}
	activeWorkers      atomic.Int32
	verifiedTotal      atomic.Uint64
	rejectedTotal      atomic.Uint64
	unavailableTotal   atomic.Uint64
	totalDurationNanos atomic.Uint64

	probeOnce  sync.Once
	probeErr   error
	leanVer    string
	usingBwrap bool

	lspMu    sync.Mutex
	lspPools map[string]*lspPool
}

// NewLocalVerifier constructs a LocalVerifier using explicit or auto-detected paths.
func NewLocalVerifier(cfg LocalConfig) *LocalVerifier {
	maxW := cfg.MaxWorkers
	if maxW <= 0 {
		if raw := strings.TrimSpace(os.Getenv("LEAN4_WORKERS")); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 16 {
				maxW = n
			}
		}
	}
	if maxW <= 0 {
		maxW = defaultMaxWorkers
	}
	qTimeout := cfg.QueueTimeout
	if qTimeout <= 0 {
		qTimeout = defaultQueueTimeout
	}
	eTimeout := cfg.ExecTimeout
	if eTimeout <= 0 {
		eTimeout = defaultExecTimeout
	}
	memMB := cfg.MemoryMB
	if memMB <= 0 {
		memMB = defaultLeanMemoryMB
	}
	leanBin := strings.TrimSpace(cfg.LeanBin)
	if leanBin == "" {
		leanBin = resolveLeanBin()
	}
	bwrapBin := strings.TrimSpace(cfg.BwrapBin)
	if bwrapBin == "" {
		if p, err := exec.LookPath("bwrap"); err == nil {
			bwrapBin = p
		}
	}
	return &LocalVerifier{
		leanBin:          leanBin,
		bwrapBin:         bwrapBin,
		mathlibDir:       strings.TrimSpace(cfg.MathlibDir),
		allowUnsandboxed: cfg.AllowUnsandboxed,
		queueTimeout:     qTimeout,
		execTimeout:      eTimeout,
		memoryMB:         memMB,
		sem:              make(chan struct{}, maxW),
	}
}

func resolveLeanBin() string {
	if explicit := strings.TrimSpace(os.Getenv("LEAN4_BIN")); explicit != "" {
		return explicit
	}
	if p, err := exec.LookPath("lean"); err == nil {
		return p
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidate := filepath.Join(home, ".elan", "bin", "lean")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return ""
}

func findFormalDir() string {
	wd, err := os.Getwd()
	if err != nil {
		return ""
	}
	dir := wd
	for i := 0; i < 6; i++ {
		cand := filepath.Join(dir, "formal", "lean-toolchain")
		if _, err := os.Stat(cand); err == nil {
			return filepath.Join(dir, "formal")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

// resolveMathlibLake locates a precompiled `.lake` directory containing
// Mathlib `.olean` libraries and returns the lake directory plus LEAN_PATH.
func resolveMathlibLake(explicitDir, leanPrefix string) (lakeDir, leanPath string) {
	candidates := make([]string, 0, 3)
	if explicitDir != "" {
		candidates = append(candidates, explicitDir, filepath.Join(explicitDir, ".lake"))
	}
	if envDir := strings.TrimSpace(os.Getenv("LEAN4_MATHLIB_DIR")); envDir != "" {
		candidates = append(candidates, envDir, filepath.Join(envDir, ".lake"))
	}
	if formalDir := findFormalDir(); formalDir != "" {
		candidates = append(candidates, filepath.Join(formalDir, "mathlib", ".lake"))
	}
	for _, cand := range candidates {
		abs, err := filepath.Abs(cand)
		if err != nil {
			continue
		}
		mathlibLib := filepath.Join(abs, "packages", "mathlib", ".lake", "build", "lib", "lean")
		if fi, err := os.Stat(mathlibLib); err != nil || !fi.IsDir() {
			continue
		}
		var entries []string
		pkgDir := filepath.Join(abs, "packages")
		if pkgs, err := os.ReadDir(pkgDir); err == nil {
			for _, p := range pkgs {
				if !p.IsDir() {
					continue
				}
				lib := filepath.Join(pkgDir, p.Name(), ".lake", "build", "lib", "lean")
				if fi, err := os.Stat(lib); err == nil && fi.IsDir() {
					entries = append(entries, lib)
				}
			}
		}
		projectLib := filepath.Join(abs, "build", "lib", "lean")
		if fi, err := os.Stat(projectLib); err == nil && fi.IsDir() {
			entries = append(entries, projectLib)
		}
		if leanPrefix != "" {
			stdLib := filepath.Join(leanPrefix, "lib", "lean")
			if fi, err := os.Stat(stdLib); err == nil && fi.IsDir() {
				entries = append(entries, stdLib)
			}
		}
		if len(entries) > 0 {
			return abs, strings.Join(entries, string(os.PathListSeparator))
		}
	}
	return "", ""
}

func (v *LocalVerifier) probe() error {
	v.probeOnce.Do(func() {
		if v.leanBin == "" {
			v.probeErr = errors.New("lean binary not found")
			return
		}
		// Resolve concrete toolchain binary behind elan shim so bwrap can ro-bind
		// the exact toolchain prefix without exposing ~/.elan or $HOME. Run inside
		// formal/ when available so elan picks up formal/lean-toolchain automatically.
		prefixCmd := exec.Command(v.leanBin, "--print-prefix")
		if formalDir := findFormalDir(); formalDir != "" {
			prefixCmd.Dir = formalDir
		}
		prefixOut, err := prefixCmd.Output()
		if err != nil {
			v.probeErr = fmt.Errorf("lean --print-prefix failed: %w", err)
			return
		}
		prefix := strings.TrimSpace(string(prefixOut))
		concrete := filepath.Join(prefix, "bin", "lean")
		if _, err := os.Stat(concrete); err == nil {
			v.leanBin = concrete
			v.leanPrefix = prefix
		} else {
			v.leanPrefix = filepath.Dir(filepath.Dir(v.leanBin))
		}

		verOut, err := exec.Command(v.leanBin, "--version").Output()
		if err != nil {
			v.probeErr = fmt.Errorf("lean --version failed: %w", err)
			return
		}
		v.leanVer = strings.TrimSpace(string(verOut))
		if lakeDir, lp := resolveMathlibLake(v.mathlibDir, v.leanPrefix); lakeDir != "" && lp != "" {
			v.mathlibLakeDir = lakeDir
			v.mathlibLeanPath = lp
			v.mathlibReady = true
		}

		if v.bwrapBin != "" {
			// Verify bwrap can execute lean --version in isolated namespaces.
			args := v.buildBwrapArgs([]string{"--version"}, false)
			cmd := exec.Command(v.bwrapBin, args...)
			if out, berr := cmd.CombinedOutput(); berr == nil {
				v.usingBwrap = true
				return
			} else if !v.allowUnsandboxed {
				v.probeErr = fmt.Errorf("bubblewrap sandbox probe failed: %w (%s)", berr, strings.TrimSpace(string(out)))
				return
			}
		} else if !v.allowUnsandboxed {
			v.probeErr = errors.New("bubblewrap (bwrap) binary not found")
			return
		}
	})
	return v.probeErr
}

// Health returns runtime readiness information for /health checks.
func (v *LocalVerifier) Health() (ok bool, leanVersion string, sandboxed bool, detail string) {
	if err := v.probe(); err != nil {
		return false, "", false, err.Error()
	}
	return true, v.leanVer, v.usingBwrap, "ok"
}

// Stats reports current utilization and counters for Prometheus scraping.
func (v *LocalVerifier) Stats() RuntimeStats {
	return RuntimeStats{
		Mode:               "local",
		Sandboxed:          v.usingBwrap,
		MathlibReady:       v.mathlibReady,
		PoolSize:           cap(v.sem),
		ActiveWorkers:      int(v.activeWorkers.Load()),
		VerifiedTotal:      v.verifiedTotal.Load(),
		RejectedTotal:      v.rejectedTotal.Load(),
		UnavailableTotal:   v.unavailableTotal.Load(),
		TotalDurationNanos: v.totalDurationNanos.Load(),
	}
}

func (v *LocalVerifier) buildBwrapArgs(leanArgs []string, useMathlib bool) []string {
	args := make([]string, 0, 52)
	if os.Geteuid() != 0 {
		args = append(args, "--unshare-user")
	}
	args = append(args,
		"--die-with-parent",
		"--new-session",
		"--unshare-net",
		"--unshare-pid",
		"--proc", "/proc",
		"--dev", "/dev",
		"--tmpfs", "/tmp",
		"--clearenv",
		"--setenv", "PATH", "/usr/bin:/bin",
		"--setenv", "HOME", "/tmp",
		"--setenv", "TZ", "UTC",
	)
	if useMathlib && v.mathlibLeanPath != "" {
		args = append(args, "--setenv", "LEAN_PATH", v.mathlibLeanPath)
	}
	bound := map[string]bool{}
	for _, sysdir := range []string{
		"/usr",
		"/lib",
		"/lib64",
		"/bin",
		"/etc/ld.so.cache",
		"/etc/ld.so.conf",
		"/etc/ld.so.conf.d",
		"/etc/localtime",
	} {
		fi, err := os.Lstat(sysdir)
		if err != nil {
			continue
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			if target, rerr := os.Readlink(sysdir); rerr == nil {
				args = append(args, "--symlink", target, sysdir)
				bound[sysdir] = true
			}
			continue
		}
		args = append(args, "--ro-bind", sysdir, sysdir)
		bound[sysdir] = true
	}
	if v.leanPrefix != "" && !bound[v.leanPrefix] && !strings.HasPrefix(v.leanPrefix, "/usr/") && v.leanPrefix != "/usr" {
		args = append(args, "--ro-bind", v.leanPrefix, v.leanPrefix)
		bound[v.leanPrefix] = true
	}
	if useMathlib && v.mathlibLakeDir != "" && !bound[v.mathlibLakeDir] {
		args = append(args, "--ro-bind", v.mathlibLakeDir, v.mathlibLakeDir)
		bound[v.mathlibLakeDir] = true
	}
	args = append(args, "--chdir", "/tmp", v.leanBin)
	args = append(args, leanArgs...)
	return args
}

// Verify runs the four-layer Lean 4 verification pipeline.
func (v *LocalVerifier) Verify(ctx context.Context, req Request) Result {
	start := time.Now()
	source, bodyStartLine, err := AssembleSource(req)
	if err != nil {
		v.rejectedTotal.Add(1)
		diags := []Diagnostic{{
			Line:     1,
			Column:   1,
			Severity: "error",
			Message:  err.Error(),
		}}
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
			Retryable:   true,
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

	// Acquire bounded concurrency slot; fail open as Unavailable under saturation.
	waitTimer := time.NewTimer(v.queueTimeout)
	select {
	case v.sem <- struct{}{}:
		waitTimer.Stop()
		v.activeWorkers.Add(1)
		defer func() {
			v.activeWorkers.Add(-1)
			<-v.sem
		}()
	case <-waitTimer.C:
		v.unavailableTotal.Add(1)
		return Result{
			Verified:    false,
			Unavailable: true,
			Retryable:   true,
			Feedback:    "Lean 4 verifier is busy; try again in a moment.",
			ElapsedMs:   time.Since(start).Milliseconds(),
		}
	case <-ctx.Done():
		waitTimer.Stop()
		v.unavailableTotal.Add(1)
		return Result{
			Verified:    false,
			Unavailable: true,
			Feedback:    "Lean 4 verification was canceled before starting.",
			ElapsedMs:   time.Since(start).Milliseconds(),
		}
	}

	execTimeout := v.execTimeout
	if useMathlib && execTimeout < mathlibMinExecTimeout {
		execTimeout = mathlibMinExecTimeout
	}
	runCtx, cancel := context.WithTimeout(ctx, execTimeout)
	defer cancel()

	stdout, stderr, exitCode, timedOut, execErr := v.execSandboxed(runCtx, source, useMathlib)
	dur := time.Since(start)
	v.totalDurationNanos.Add(uint64(dur.Nanoseconds()))
	elapsed := dur.Milliseconds()

	if timedOut {
		// Deterministic heartbeat timeout produces a normal exit code 1 with
		// `maximum number of heartbeats` in output. A wall-clock timeout means
		// the worker itself stalled or was throttled: treat as Unavailable per ADR-006.
		v.unavailableTotal.Add(1)
		return Result{
			Verified:    false,
			Unavailable: true,
			Retryable:   true,
			Feedback:    "Lean 4 verification timed out; no attempt was penalized.",
			ElapsedMs:   elapsed,
		}
	}
	if execErr != nil {
		v.unavailableTotal.Add(1)
		return Result{
			Verified:    false,
			Unavailable: true,
			Feedback:    "Lean 4 verifier could not complete this check.",
			ElapsedMs:   elapsed,
		}
	}

	bodyLines := len(strings.Split(strings.ReplaceAll(req.Body, "\r\n", "\n"), "\n"))
	diags, goals, axioms, sawAxiomLine, disallowed := ParseOutput(stdout, stderr, req.TheoremName, bodyStartLine, bodyLines)

	hasErrorDiag := false
	for _, d := range diags {
		if d.Severity == "error" {
			hasErrorDiag = true
			break
		}
	}

	if exitCode == 0 && !hasErrorDiag {
		if len(disallowed) > 0 {
			v.rejectedTotal.Add(1)
			msg := fmt.Sprintf("Proof uses disallowed axiom(s): %s.", strings.Join(disallowed, ", "))
			allDiags := append(diags, Diagnostic{Line: 1, Column: 1, Severity: "error", Category: CategoryProofError, Message: msg})
			return Result{
				Verified:       false,
				StatusCategory: CategoryProofError,
				Feedback:       msg,
				Diagnostics:    allDiags,
				Goals:          goals,
				Axioms:         axioms,
				ElapsedMs:      elapsed,
			}
		}
		if sawAxiomLine {
			v.verifiedTotal.Add(1)
			return Result{
				Verified:       true,
				StatusCategory: CategoryVerified,
				Feedback:       "Lean 4 kernel verified the proof using standard axioms only.",
				Diagnostics:    diags,
				Axioms:         axioms,
				ElapsedMs:      elapsed,
			}
		}
	}

	if exitCode != 0 && !hasErrorDiag {
		// Non-zero exit without Lean diagnostics indicates OOM / SIGKILL / sandbox
		// infrastructure fault rather than a mathematical error: mark Unavailable (ADR-006).
		if strings.Contains(strings.ToLower(stderr), "out of memory") || exitCode < 0 || exitCode >= 128 {
			v.unavailableTotal.Add(1)
			return Result{
				Verified:    false,
				Unavailable: true,
				Retryable:   true,
				Feedback:    "Lean 4 verifier hit a resource limit; no attempt was penalized.",
				ElapsedMs:   elapsed,
			}
		}
	}

	v.rejectedTotal.Add(1)
	statusCat, envHint, enriched := ClassifyDiagnostics(req.Profile, req.Body, diags, goals, false)
	fb := "The proof does not verify yet. Review the Lean 4 diagnostics and remaining goals."
	if envHint != "" {
		fb = envHint
	} else if len(enriched) > 0 {
		first := strings.SplitN(enriched[0].Message, "\n", 2)[0]
		if len(first) > 160 {
			first = first[:157] + "..."
		}
		fb = fmt.Sprintf("Line %d: %s", enriched[0].Line, first)
	} else if !sawAxiomLine && exitCode == 0 {
		fb = "Lean did not confirm the expected theorem declaration and axiom audit."
	}
	return Result{
		Verified:        false,
		StatusCategory:  statusCat,
		EnvironmentHint: envHint,
		Feedback:        fb,
		Diagnostics:     enriched,
		Goals:           goals,
		Axioms:          axioms,
		ElapsedMs:       elapsed,
	}
}

type limitedBuffer struct {
	buf bytes.Buffer
	cap int
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	rem := l.cap - l.buf.Len()
	if rem > 0 {
		if len(p) > rem {
			_, _ = l.buf.Write(p[:rem])
		} else {
			_, _ = l.buf.Write(p)
		}
	}
	return len(p), nil
}

// execSandboxed runs `lean --stdin` on a thread-pinned goroutine so Linux
// `bwrap --die-with-parent` (PR_SET_PDEATHSIG) never misfires on goroutine
// thread migration, and kills the full process group on context expiration.
func (v *LocalVerifier) execSandboxed(ctx context.Context, source string, useMathlib bool) (stdout, stderr string, exitCode int, timedOut bool, execErr error) {
	type outcome struct {
		stdout   string
		stderr   string
		exitCode int
		timedOut bool
		err      error
	}
	done := make(chan outcome, 1)

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		memMB := v.memoryMB
		if useMathlib && memMB < mathlibMinMemoryMB {
			memMB = mathlibMinMemoryMB
		}
		leanArgs := []string{
			"-M", strconv.Itoa(memMB),
			"-T", strconv.Itoa(defaultLeanStackKB),
			"--stdin",
		}
		var cmd *exec.Cmd
		if v.usingBwrap {
			cmd = exec.Command(v.bwrapBin, v.buildBwrapArgs(leanArgs, useMathlib)...)
		} else {
			cmd = exec.Command(v.leanBin, leanArgs...)
			env := []string{"PATH=/usr/bin:/bin", "HOME=/tmp", "TZ=UTC"}
			if useMathlib && v.mathlibLeanPath != "" {
				env = append(env, "LEAN_PATH="+v.mathlibLeanPath)
			}
			cmd.Env = env
		}
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		cmd.Stdin = strings.NewReader(source)
		outBuf := &limitedBuffer{cap: maxOutputBytes}
		errBuf := &limitedBuffer{cap: maxOutputBytes}
		cmd.Stdout = outBuf
		cmd.Stderr = errBuf

		if err := cmd.Start(); err != nil {
			done <- outcome{err: err}
			return
		}

		waitCh := make(chan error, 1)
		go func() {
			waitCh <- cmd.Wait()
		}()

		var waitErr error
		var wasTimeout bool
		select {
		case waitErr = <-waitCh:
		case <-ctx.Done():
			wasTimeout = true
			if cmd.Process != nil {
				_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			}
			waitErr = <-waitCh
		}

		code := 0
		if waitErr != nil {
			var ee *exec.ExitError
			if errors.As(waitErr, &ee) {
				code = ee.ExitCode()
			} else if !wasTimeout {
				done <- outcome{err: waitErr}
				return
			}
		}
		done <- outcome{
			stdout:   outBuf.buf.String(),
			stderr:   errBuf.buf.String(),
			exitCode: code,
			timedOut: wasTimeout,
		}
	}()

	res := <-done
	return res.stdout, res.stderr, res.exitCode, res.timedOut, res.err
}

func (v *LocalVerifier) lspPoolFor(profile string) *lspPool {
	v.lspMu.Lock()
	defer v.lspMu.Unlock()
	if v.lspPools == nil {
		v.lspPools = map[string]*lspPool{}
	}
	if p := v.lspPools[profile]; p != nil {
		return p
	}
	maxWorkers := lspMaxWorkersInitStd
	if profile == ProfileMathlib {
		maxWorkers = lspMaxWorkersMathlib
	}
	p := newLSPPool(profile, maxWorkers)
	v.lspPools[profile] = p
	return p
}
