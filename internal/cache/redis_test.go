package cache

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMemoryStoreTTLEvictionAndStats(t *testing.T) {
	m := NewMemoryStore(64)
	ctx := context.Background()

	if _, ok := m.Get(ctx, "missing"); ok {
		t.Fatalf("expected miss")
	}
	m.Set(ctx, "k1", []byte("hello"), 50*time.Millisecond)
	got, ok := m.Get(ctx, "k1")
	if !ok || string(got) != "hello" {
		t.Fatalf("Get k1 = %q, %v; want hello, true", string(got), ok)
	}
	m.Delete(ctx, "k1")
	if _, ok := m.Get(ctx, "k1"); ok {
		t.Fatalf("expected miss after delete")
	}
	st := m.Stats()
	if st.Mode != "memory" || st.Hits != 1 || st.Misses != 2 {
		t.Fatalf("unexpected stats: %+v", st)
	}
}

type fakeRESPServer struct {
	addr   string
	mu     sync.Mutex
	calls  [][]string
	closed bool
}

func startFakeRESP(t *testing.T, reply func(args []string) string) *fakeRESPServer {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	f := &fakeRESPServer{addr: ln.Addr().String()}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go f.serve(conn, reply)
		}
	}()
	t.Cleanup(func() {
		f.mu.Lock()
		f.closed = true
		f.mu.Unlock()
		_ = ln.Close()
	})
	return f
}

func (f *fakeRESPServer) serve(conn net.Conn, reply func(args []string) string) {
	defer conn.Close()
	br := bufio.NewReader(conn)
	for {
		args, err := readRESPCommand(br)
		if err != nil {
			return
		}
		f.mu.Lock()
		f.calls = append(f.calls, args)
		closed := f.closed
		f.mu.Unlock()
		if closed {
			return
		}
		out := reply(args)
		if out == "" {
			return
		}
		if _, err := conn.Write([]byte(out)); err != nil {
			return
		}
	}
}

func readRESPCommand(br *bufio.Reader) ([]string, error) {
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

func (f *fakeRESPServer) snapshot() [][]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([][]string, len(f.calls))
	for i := range f.calls {
		out[i] = append([]string(nil), f.calls[i]...)
	}
	return out
}

func TestRedisStatsCountsAttemptedSucceededErrors(t *testing.T) {
	fake := startFakeRESP(t, func(args []string) string {
		switch args[0] {
		case "PING":
			return "+PONG\r\n"
		case "GET":
			return "$5\r\nhello\r\n"
		case "SET":
			return "+OK\r\n"
		case "DEL":
			return "-ERR unavailable\r\n"
		default:
			return "-ERR unsupported\r\n"
		}
	})
	client, err := NewRedisClient("redis://" + fake.addr)
	if err != nil {
		t.Fatalf("NewRedisClient: %v", err)
	}
	defer client.Close()

	ctx := context.Background()
	if _, err := client.Get(ctx, "k"); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if err := client.Set(ctx, "k", []byte("v"), time.Second); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if err := client.Delete(ctx, "k"); err == nil {
		t.Fatal("Delete expected error")
	}

	st := client.Stats()
	if st.Attempted != 4 || st.Succeeded != 3 || st.Errors != 1 {
		t.Fatalf("stats = %+v, want attempted 4 succeeded 3 errors 1", st)
	}
	if got := st.ByCommand["ping"]; got.Attempted != 1 || got.Succeeded != 1 || got.Errors != 0 {
		t.Errorf("ping stats = %+v", got)
	}
	if got := st.ByCommand["get"]; got.Attempted != 1 || got.Succeeded != 1 {
		t.Errorf("get stats = %+v", got)
	}
	if got := st.ByCommand["set"]; got.Attempted != 1 || got.Succeeded != 1 {
		t.Errorf("set stats = %+v", got)
	}
	if got := st.ByCommand["del"]; got.Attempted != 1 || got.Errors != 1 || got.Succeeded != 0 {
		t.Errorf("del stats = %+v", got)
	}
	if got := st.ByCommand["eval"]; got.Attempted != 0 {
		t.Errorf("eval stats = %+v, want zero", got)
	}

	var nilClient *RedisClient
	if st := nilClient.Stats(); st.Attempted != 0 || st.ByCommand == nil {
		t.Errorf("nil stats = %+v", st)
	}
}

func TestRedisSharedAbuseWindowAndLeasesLive(t *testing.T) {
	rawURL := os.Getenv("TEST_REDIS_URL")
	if rawURL == "" {
		t.Skip("TEST_REDIS_URL not set; skipping live Redis integration test")
	}
	client, err := NewRedisClient(rawURL)
	if err != nil {
		t.Fatalf("NewRedisClient: %v", err)
	}
	defer client.Close()
	ctx := context.Background()
	prefix := fmt.Sprintf("mathua-test:%s:", time.Now().Format("150405.000000"))

	windowKey := prefix + "abuse:window"
	for i := 1; i <= 3; i++ {
		n, err := client.IncrementWindow(ctx, windowKey, 200*time.Millisecond)
		if err != nil || n != int64(i) {
			t.Fatalf("IncrementWindow call %d = %d, err=%v", i, n, err)
		}
	}
	time.Sleep(260 * time.Millisecond)
	if n, err := client.IncrementWindow(ctx, windowKey, time.Second); err != nil || n != 1 {
		t.Fatalf("IncrementWindow after expiry = %d, err=%v; want 1", n, err)
	}

	globalKey := prefix + "conc:default:global"
	userA := prefix + "conc:default:user:a"
	userB := prefix + "conc:default:user:b"
	now := time.Now()
	if ok, err := client.AcquireLease(ctx, globalKey, userA, "a1", 2, 3, now, time.Second); err != nil || !ok {
		t.Fatalf("acquire a1 = %v, err=%v", ok, err)
	}
	if ok, err := client.AcquireLease(ctx, globalKey, userA, "a2", 2, 3, now, time.Second); err != nil || !ok {
		t.Fatalf("acquire a2 = %v, err=%v", ok, err)
	}
	if ok, err := client.AcquireLease(ctx, globalKey, userA, "a3", 2, 3, now, time.Second); err != nil || ok {
		t.Fatalf("acquire a3 = %v, err=%v; want per-user refusal", ok, err)
	}
	if ok, err := client.AcquireLease(ctx, globalKey, userB, "b1", 2, 3, now, time.Second); err != nil || !ok {
		t.Fatalf("acquire b1 = %v, err=%v", ok, err)
	}
	if ok, err := client.AcquireLease(ctx, globalKey, userB, "b2", 2, 3, now, time.Second); err != nil || ok {
		t.Fatalf("acquire b2 = %v, err=%v; want global refusal", ok, err)
	}
	if err := client.ReleaseLease(ctx, globalKey, userA, "a1"); err != nil {
		t.Fatalf("release a1: %v", err)
	}
	if ok, err := client.AcquireLease(ctx, globalKey, userB, "b2", 2, 3, now, time.Second); err != nil || !ok {
		t.Fatalf("acquire b2 after release = %v, err=%v", ok, err)
	}

	// An unreleased lease expires by itself instead of leaking a permit. Use
	// a separate global key so the leases held above do not consume its cap.
	expGlobal := prefix + "conc:default:exp:global"
	expUser := prefix + "conc:default:user:exp"
	if ok, err := client.AcquireLease(ctx, expGlobal, expUser, "e1", 1, 3, now, 150*time.Millisecond); err != nil || !ok {
		t.Fatalf("acquire e1 = %v, err=%v", ok, err)
	}
	if ok, err := client.AcquireLease(ctx, expGlobal, expUser, "e2", 1, 3, now, 150*time.Millisecond); err != nil || ok {
		t.Fatalf("acquire e2 before expiry = %v, err=%v; want refusal", ok, err)
	}
	later := now.Add(300 * time.Millisecond)
	if ok, err := client.AcquireLease(ctx, expGlobal, expUser, "e3", 1, 3, later, 150*time.Millisecond); err != nil || !ok {
		t.Fatalf("acquire e3 after expiry = %v, err=%v; want success", ok, err)
	}

	if st := client.Stats(); st.ByCommand["eval"].Attempted == 0 || st.Errors != 0 {
		t.Fatalf("unexpected eval stats: %+v", st)
	}
}

func TestRedisStoreAndDistributedTokenBucketLive(t *testing.T) {
	rawURL := os.Getenv("TEST_REDIS_URL")
	if rawURL == "" {
		t.Skip("TEST_REDIS_URL not set; skipping live Redis integration test")
	}
	client, err := NewRedisClient(rawURL)
	if err != nil {
		t.Fatalf("NewRedisClient: %v", err)
	}
	defer client.Close()

	store := NewRedisStore(client, "mathua-test:")
	ctx := context.Background()
	key := "entitlement:student-1"
	store.Set(ctx, key, []byte(`{"plan":"premium"}`), 30*time.Second)
	got, ok := store.Get(ctx, key)
	if !ok || string(got) != `{"plan":"premium"}` {
		t.Fatalf("Redis Get = %q, %v", string(got), ok)
	}
	store.Delete(ctx, key)
	if _, ok := store.Get(ctx, key); ok {
		t.Fatalf("expected miss after Redis Delete")
	}

	// Distributed token bucket: burst 2, 1 per hour -> first 2 pass, 3rd fails.
	rlKey := "mathua-test:rl:" + time.Now().Format("150405.000000")
	now := time.Now()
	for i := 0; i < 2; i++ {
		allowed, err := client.AllowTokenBucket(ctx, rlKey, 1, 2, time.Hour, now)
		if err != nil || !allowed {
			t.Fatalf("call %d expected allowed=true, got %v err=%v", i+1, allowed, err)
		}
	}
	allowed, err := client.AllowTokenBucket(ctx, rlKey, 1, 2, time.Hour, now)
	if err != nil || allowed {
		t.Fatalf("3rd call expected allowed=false, got %v err=%v", allowed, err)
	}
}
