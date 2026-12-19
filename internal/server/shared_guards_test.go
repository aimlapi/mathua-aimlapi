package server

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/cache"
)

type fakeRedisRESP struct {
	addr  string
	mu    sync.Mutex
	calls [][]string
}

func startFakeRedisRESP(t *testing.T, reply func(args []string) string) *fakeRedisRESP {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	f := &fakeRedisRESP{addr: ln.Addr().String()}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go f.serve(conn, reply)
		}
	}()
	t.Cleanup(func() { _ = ln.Close() })
	return f
}

func (f *fakeRedisRESP) serve(conn net.Conn, reply func(args []string) string) {
	defer conn.Close()
	br := bufio.NewReader(conn)
	for {
		args, err := readFakeRESPCommand(br)
		if err != nil {
			return
		}
		f.mu.Lock()
		f.calls = append(f.calls, args)
		f.mu.Unlock()
		out := reply(args)
		if out == "" {
			return
		}
		if _, err := conn.Write([]byte(out)); err != nil {
			return
		}
	}
}

func readFakeRESPCommand(br *bufio.Reader) ([]string, error) {
	line, err := br.ReadString('\n')
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(line, "*") {
		return nil, fmt.Errorf("expected array, got %q", line)
	}
	n, err := strconv.Atoi(strings.TrimSpace(line[1:]))
	if err != nil || n < 0 {
		return nil, fmt.Errorf("bad array length %q", line)
	}
	args := make([]string, n)
	for i := 0; i < n; i++ {
		hdr, err := br.ReadString('\n')
		if err != nil {
			return nil, err
		}
		if !strings.HasPrefix(hdr, "$") {
			return nil, fmt.Errorf("expected bulk string, got %q", hdr)
		}
		size, err := strconv.Atoi(strings.TrimSpace(hdr[1:]))
		if err != nil || size < 0 {
			return nil, fmt.Errorf("bad bulk length %q", hdr)
		}
		buf := make([]byte, size+2)
		if _, err := io.ReadFull(br, buf); err != nil {
			return nil, err
		}
		args[i] = string(buf[:size])
	}
	return args, nil
}

func (f *fakeRedisRESP) snapshot() [][]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([][]string, len(f.calls))
	for i := range f.calls {
		out[i] = append([]string(nil), f.calls[i]...)
	}
	return out
}

func (f *fakeRedisRESP) evalCalls() [][]string {
	var out [][]string
	for _, call := range f.snapshot() {
		if len(call) > 0 && call[0] == "EVAL" {
			out = append(out, call)
		}
	}
	return out
}

func newFakeRedisClient(t *testing.T, reply func(args []string) string) (*cache.RedisClient, *fakeRedisRESP) {
	t.Helper()
	fake := startFakeRedisRESP(t, func(args []string) string {
		if len(args) > 0 && args[0] == "PING" {
			return "+PONG\r\n"
		}
		return reply(args)
	})
	client, err := cache.NewRedisClient("redis://" + fake.addr)
	if err != nil {
		t.Fatalf("NewRedisClient: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client, fake
}

func TestHashedIdentityKeyTokenizesPII(t *testing.T) {
	t.Setenv("MATHUA_REDIS_PREFIX", "unit:")
	id := "ip:203.0.113.5"
	h := hashedIdentityKey("abuse", id)
	if len(h) != 64 {
		t.Fatalf("hash length = %d, want 64", len(h))
	}
	if h != hashedIdentityKey("abuse", id) {
		t.Fatal("hash is not deterministic")
	}
	if h == hashedIdentityKey("conc:slow:user", id) {
		t.Fatal("hash is not domain separated")
	}
	for _, raw := range []string{"203.0.113.5", "ip:"} {
		if strings.Contains(h, raw) {
			t.Fatalf("hash %q contains raw identity fragment %q", h, raw)
		}
	}
	abuseKey := abuseRedisKey(id)
	if abuseKey != "unit:abuse:"+h {
		t.Fatalf("abuseRedisKey = %q", abuseKey)
	}

	g := newUserConcurrencyGuardWithGlobal(3, 16)
	globalKey, userKey := g.redisKeys("student:secret-student-id")
	if globalKey != "unit:conc:slow:global" {
		t.Errorf("global key = %q", globalKey)
	}
	if !strings.HasPrefix(userKey, "unit:conc:slow:user:") || strings.Contains(userKey, "secret-student-id") {
		t.Errorf("user key leaked identity or has wrong prefix: %q", userKey)
	}
}

func TestAbuseTrackerSharedFallbackWhenRedisFails(t *testing.T) {
	t.Setenv("MATHUA_REDIS_PREFIX", "unit:")
	client, fake := newFakeRedisClient(t, func(args []string) string {
		return "-ERR unavailable\r\n"
	})
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	a := &abuseTracker{
		entries:   map[string]abuseEntry{},
		maxKeys:   10,
		threshold: 3,
		window:    time.Minute,
		now:       func() time.Time { return now },
	}
	a.attachRedis(client)
	for i := 0; i < 2; i++ {
		if a.Observe("ip:203.0.113.5") {
			t.Fatalf("flagged early at %d", i+1)
		}
	}
	if !a.Observe("ip:203.0.113.5") {
		t.Fatal("local fallback did not flag at threshold")
	}
	if a.Flagged() != 1 {
		t.Fatalf("flagged = %d, want 1", a.Flagged())
	}
	if len(fake.evalCalls()) != 1 {
		t.Fatalf("EVAL calls = %d, want 1 while circuit is open", len(fake.evalCalls()))
	}
	st := client.Stats()
	if st.ByCommand["eval"].Attempted != 1 || st.ByCommand["eval"].Errors != 1 {
		t.Fatalf("eval stats = %+v, want one error", st.ByCommand["eval"])
	}
	now = now.Add(2 * time.Minute)
	if a.Observe("ip:203.0.113.5") {
		t.Error("local window did not reset")
	}
}

func TestAbuseTrackerSharedRedisSuccessKeysAndFlag(t *testing.T) {
	t.Setenv("MATHUA_REDIS_PREFIX", "unit:")
	var n atomic.Int64
	client, fake := newFakeRedisClient(t, func(args []string) string {
		call := n.Add(1)
		if call == 1 {
			return ":3\r\n"
		}
		return ":4\r\n"
	})
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	a := &abuseTracker{
		entries:   map[string]abuseEntry{},
		maxKeys:   10,
		threshold: 3,
		window:    time.Minute,
		now:       func() time.Time { return now },
	}
	a.attachRedis(client)
	if !a.Observe("ip:203.0.113.9") {
		t.Fatal("shared threshold crossing did not flag")
	}
	if a.Observe("ip:203.0.113.9") {
		t.Fatal("count above threshold should not flag again in the same window")
	}
	if a.Flagged() != 1 {
		t.Fatalf("flagged = %d, want 1", a.Flagged())
	}
	if len(a.entries) != 0 {
		t.Fatalf("shared success touched local map: %+v", a.entries)
	}
	calls := fake.evalCalls()
	if len(calls) != 2 {
		t.Fatalf("EVAL calls = %d, want 2", len(calls))
	}
	if len(calls[0]) != 5 {
		t.Fatalf("IncrementWindow args = %v", calls[0])
	}
	if got, want := calls[0][3], abuseRedisKey("ip:203.0.113.9"); got != want {
		t.Fatalf("abuse key = %q, want %q", got, want)
	}
	if strings.Contains(calls[0][3], "203.0.113.9") {
		t.Fatalf("abuse key contains raw IP: %q", calls[0][3])
	}
	if calls[0][4] != "60000" {
		t.Fatalf("window ms = %q, want 60000", calls[0][4])
	}
}

func TestConcurrencyGuardSharedFallbackWhenRedisFails(t *testing.T) {
	t.Setenv("MATHUA_REDIS_PREFIX", "unit:")
	client, fake := newFakeRedisClient(t, func(args []string) string {
		return "-ERR unavailable\r\n"
	})
	g := newUserConcurrencyGuardWithGlobal(1, 2)
	g.attachRedis("slow", client)
	lease, ok := g.acquireLease("student:alice")
	if !ok || lease.shared {
		t.Fatalf("first fallback acquire = %+v, %v; want local lease", lease, ok)
	}
	if _, ok := g.acquireLease("student:alice"); ok {
		t.Fatal("local fallback did not enforce per-user limit")
	}
	g.releaseLease(lease)
	if lease, ok := g.acquireLease("student:alice"); !ok || lease.shared {
		t.Fatal("local permit was not released")
	}
	if len(fake.evalCalls()) != 1 {
		t.Fatalf("EVAL calls = %d, want 1 while circuit is open", len(fake.evalCalls()))
	}
	st := client.Stats()
	if st.ByCommand["eval"].Attempted != 1 || st.ByCommand["eval"].Errors != 1 {
		t.Fatalf("eval stats = %+v, want one error", st.ByCommand["eval"])
	}
}

func TestConcurrencyGuardSharedSuccessKeysAndRelease(t *testing.T) {
	t.Setenv("MATHUA_REDIS_PREFIX", "unit:")
	client, fake := newFakeRedisClient(t, func(args []string) string {
		return ":1\r\n"
	})
	g := newUserConcurrencyGuardWithGlobal(3, 16)
	g.attachRedis("slow", client)
	g.now = func() time.Time { return time.UnixMilli(1700000000000) }
	lease, ok := g.acquireLease("student:alice")
	if !ok || !lease.shared || lease.token == "" {
		t.Fatalf("acquireLease = %+v, %v; want shared lease", lease, ok)
	}
	g.releaseLease(lease)

	calls := fake.evalCalls()
	if len(calls) != 2 {
		t.Fatalf("EVAL calls = %d, want acquire and release", len(calls))
	}
	acq := calls[0]
	if len(acq) != 11 {
		t.Fatalf("acquire args = %v", acq)
	}
	if acq[3] != "unit:conc:slow:global" {
		t.Errorf("global key = %q", acq[3])
	}
	if !strings.HasPrefix(acq[4], "unit:conc:slow:user:") || strings.Contains(acq[4], "alice") {
		t.Errorf("user key = %q", acq[4])
	}
	if acq[5] != "1700000000000" || acq[6] != "1700000180000" {
		t.Errorf("lease times = now %q expires %q", acq[5], acq[6])
	}
	if acq[7] != "3" || acq[8] != "16" {
		t.Errorf("limits = user %q global %q", acq[7], acq[8])
	}
	if acq[9] != lease.token {
		t.Errorf("acquire token = %q, want %q", acq[9], lease.token)
	}
	if acq[10] != "185000" {
		t.Errorf("key ttl = %q, want 185000", acq[10])
	}
	rel := calls[1]
	if len(rel) != 6 || rel[3] != acq[3] || rel[4] != acq[4] || rel[5] != lease.token {
		t.Errorf("release args = %v", rel)
	}
}

func TestConcurrencyGuardMiddlewareRejectsSharedAndReleasesOnPanic(t *testing.T) {
	t.Setenv("MATHUA_REDIS_PREFIX", "unit:")
	ctxWithStudent := func(req *http.Request) *http.Request {
		ctx := context.WithValue(req.Context(), authStudentKey{}, "alice")
		ctx = context.WithValue(ctx, authGuestKey{}, false)
		return req.WithContext(ctx)
	}

	denyClient, denyFake := newFakeRedisClient(t, func(args []string) string { return ":0\r\n" })
	deny := newUserConcurrencyGuardWithGlobal(3, 16)
	deny.attachRedis("slow", denyClient)
	nextCalled := false
	h := deny.middleware("", func(w http.ResponseWriter, r *http.Request) { nextCalled = true })
	rec := httptest.NewRecorder()
	h(rec, ctxWithStudent(httptest.NewRequest(http.MethodPost, "/api/socratic/turn", nil)))
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") != "2" {
		t.Errorf("Retry-After = %q, want 2", rec.Header().Get("Retry-After"))
	}
	if nextCalled {
		t.Fatal("next handler ran after shared concurrency denial")
	}
	if len(denyFake.evalCalls()) != 1 {
		t.Fatalf("denial EVAL calls = %d, want 1", len(denyFake.evalCalls()))
	}

	allowClient, allowFake := newFakeRedisClient(t, func(args []string) string { return ":1\r\n" })
	allow := newUserConcurrencyGuardWithGlobal(3, 16)
	allow.attachRedis("slow", allowClient)
	panicking := allow.middleware("", func(w http.ResponseWriter, r *http.Request) {
		panic("boom") //nolint:paniclint // test intentionally panics to verify deferred permit release
	})
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic from handler")
			}
		}()
		panicking(httptest.NewRecorder(), ctxWithStudent(httptest.NewRequest(http.MethodPost, "/api/socratic/turn", nil)))
	}()
	calls := allowFake.evalCalls()
	if len(calls) != 2 {
		t.Fatalf("panic path EVAL calls = %d, want acquire and release", len(calls))
	}
	if !strings.Contains(calls[0][1], "ZADD") || !strings.Contains(calls[1][1], "ZREM") {
		t.Fatalf("unexpected scripts: acquire=%q release=%q", calls[0][1], calls[1][1])
	}
}
