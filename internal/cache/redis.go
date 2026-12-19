package cache

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ErrMiss indicates a key was not found in the cache.
var ErrMiss = errors.New("cache miss")

// RedisClient is a minimal, zero-dependency pooled RESP2 Redis client
// supporting redis:// and rediss:// (TLS), AUTH (password or ACL user+pass),
// SELECT, PING, GET, SET EX, DEL and atomic Lua EVAL.
type RedisClient struct {
	addr      string
	username  string
	password  string
	db        int
	useTLS    bool
	tlsServer string
	timeout   time.Duration

	mu    sync.Mutex
	pool  []*redisConn
	max   int
	stats redisClientStats
}

// RedisCommandStats counts operations for one Redis command category.
type RedisCommandStats struct {
	Attempted uint64
	Succeeded uint64
	Errors    uint64
}

// RedisStats is a snapshot of Redis client operation counters. It counts
// client-level operations (one AllowTokenBucket call is one EVAL operation);
// a retried stale pooled connection may send an extra wire command without
// changing the operation total.
type RedisStats struct {
	Attempted uint64
	Succeeded uint64
	Errors    uint64
	ByCommand map[string]RedisCommandStats
}

const redisCommandCategoryCount = 6

var redisCommandNames = [redisCommandCategoryCount]string{
	"ping", "get", "set", "del", "eval", "other",
}

type redisCommandCounter struct {
	attempted atomic.Uint64
	succeeded atomic.Uint64
	errors    atomic.Uint64
}

type redisClientStats struct {
	commands [redisCommandCategoryCount]redisCommandCounter
}

func redisCommandIndex(cmd string) int {
	switch strings.ToUpper(cmd) {
	case "PING":
		return 0
	case "GET":
		return 1
	case "SET":
		return 2
	case "DEL":
		return 3
	case "EVAL", "EVALSHA":
		return 4
	default:
		return 5
	}
}

// Stats returns the current Redis operation counters without sending a Redis
// command.
func (c *RedisClient) Stats() RedisStats {
	if c == nil {
		return RedisStats{ByCommand: map[string]RedisCommandStats{}}
	}
	out := RedisStats{ByCommand: make(map[string]RedisCommandStats, redisCommandCategoryCount)}
	for i, name := range redisCommandNames {
		cs := RedisCommandStats{
			Attempted: c.stats.commands[i].attempted.Load(),
			Succeeded: c.stats.commands[i].succeeded.Load(),
			Errors:    c.stats.commands[i].errors.Load(),
		}
		out.Attempted += cs.Attempted
		out.Succeeded += cs.Succeeded
		out.Errors += cs.Errors
		out.ByCommand[name] = cs
	}
	return out
}

type redisConn struct {
	conn net.Conn
	br   *bufio.Reader
	bw   *bufio.Writer
}

func (rc *redisConn) close() {
	if rc != nil && rc.conn != nil {
		_ = rc.conn.Close()
	}
}

// NewRedisClient parses a standard Redis URL (redis:// or rediss://) and
// verifies connectivity with PING.
func NewRedisClient(rawURL string) (*RedisClient, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}
	if u.Scheme != "redis" && u.Scheme != "rediss" {
		return nil, fmt.Errorf("unsupported redis scheme %q", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return nil, errors.New("redis url missing host")
	}
	port := u.Port()
	if port == "" {
		port = "6379"
	}
	var user, pass string
	if u.User != nil {
		user = u.User.Username()
		pass, _ = u.User.Password()
		// redis://:password@host has empty username, password set.
		if pass == "" && user != "" {
			pass = user
			user = ""
		}
	}
	db := 0
	if p := strings.Trim(u.Path, "/"); p != "" {
		if n, perr := strconv.Atoi(p); perr == nil && n >= 0 {
			db = n
		}
	}
	c := &RedisClient{
		addr:      net.JoinHostPort(host, port),
		username:  user,
		password:  pass,
		db:        db,
		useTLS:    u.Scheme == "rediss",
		tlsServer: host,
		timeout:   2 * time.Second,
		max:       64,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := c.Ping(ctx); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

func (c *RedisClient) Close() error {
	c.mu.Lock()
	conns := c.pool
	c.pool = nil
	c.mu.Unlock()
	for _, rc := range conns {
		rc.close()
	}
	return nil
}

func (c *RedisClient) dial(ctx context.Context) (*redisConn, error) {
	dialer := &net.Dialer{Timeout: c.timeout, KeepAlive: 30 * time.Second}
	var conn net.Conn
	var err error
	if c.useTLS {
		conn, err = tls.DialWithDialer(dialer, "tcp", c.addr, &tls.Config{
			ServerName: c.tlsServer,
			MinVersion: tls.VersionTLS12,
		})
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", c.addr)
	}
	if err != nil {
		return nil, err
	}
	rc := &redisConn{
		conn: conn,
		br:   bufio.NewReaderSize(conn, 16*1024),
		bw:   bufio.NewWriterSize(conn, 16*1024),
	}
	if c.password != "" {
		var authArgs []string
		if c.username != "" {
			authArgs = []string{"AUTH", c.username, c.password}
		} else {
			authArgs = []string{"AUTH", c.password}
		}
		if _, err := c.execOn(ctx, rc, authArgs...); err != nil {
			rc.close()
			return nil, fmt.Errorf("redis auth: %w", err)
		}
	}
	if c.db > 0 {
		if _, err := c.execOn(ctx, rc, "SELECT", strconv.Itoa(c.db)); err != nil {
			rc.close()
			return nil, fmt.Errorf("redis select: %w", err)
		}
	}
	return rc, nil
}

func (c *RedisClient) getConn(ctx context.Context) (*redisConn, error) {
	c.mu.Lock()
	if n := len(c.pool); n > 0 {
		rc := c.pool[n-1]
		c.pool = c.pool[:n-1]
		c.mu.Unlock()
		return rc, nil
	}
	c.mu.Unlock()
	return c.dial(ctx)
}

func (c *RedisClient) putConn(rc *redisConn) {
	if rc == nil {
		return
	}
	c.mu.Lock()
	if len(c.pool) < c.max {
		c.pool = append(c.pool, rc)
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()
	rc.close()
}

func (c *RedisClient) do(ctx context.Context, args ...string) (val any, err error) {
	cmdName := "other"
	if len(args) > 0 {
		cmdName = args[0]
	}
	counter := &c.stats.commands[redisCommandIndex(cmdName)]
	counter.attempted.Add(1)
	defer func() {
		if err != nil {
			counter.errors.Add(1)
		} else {
			counter.succeeded.Add(1)
		}
	}()

	rc, derr := c.getConn(ctx)
	if derr != nil {
		return nil, derr
	}
	val, err = c.execOn(ctx, rc, args...)
	if err != nil {
		rc.close()
		// Retry once on a fresh connection in case an idle pooled socket closed.
		if isNetErr(err) {
			rc2, derr := c.dial(ctx)
			if derr != nil {
				return nil, derr
			}
			val2, err2 := c.execOn(ctx, rc2, args...)
			if err2 != nil {
				rc2.close()
				return nil, err2
			}
			c.putConn(rc2)
			return val2, nil
		}
		return nil, err
	}
	c.putConn(rc)
	return val, nil
}

func isNetErr(err error) bool {
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	var ne net.Error
	return errors.As(err, &ne)
}

func (c *RedisClient) execOn(ctx context.Context, rc *redisConn, args ...string) (any, error) {
	deadline := time.Now().Add(c.timeout)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	_ = rc.conn.SetDeadline(deadline)

	// Write RESP2 array
	if _, err := fmt.Fprintf(rc.bw, "*%d\r\n", len(args)); err != nil {
		return nil, err
	}
	for _, a := range args {
		if _, err := fmt.Fprintf(rc.bw, "$%d\r\n%s\r\n", len(a), a); err != nil {
			return nil, err
		}
	}
	if err := rc.bw.Flush(); err != nil {
		return nil, err
	}
	return readRESP(rc.br)
}

func readRESP(br *bufio.Reader) (any, error) {
	line, err := br.ReadString('\n')
	if err != nil {
		return nil, err
	}
	if len(line) < 3 || line[len(line)-2] != '\r' {
		return nil, errors.New("malformed RESP line")
	}
	prefix := line[0]
	payload := line[1 : len(line)-2]
	switch prefix {
	case '+':
		return payload, nil
	case '-':
		return nil, errors.New("redis: " + payload)
	case ':':
		return strconv.ParseInt(payload, 10, 64)
	case '$':
		n, err := strconv.Atoi(payload)
		if err != nil {
			return nil, err
		}
		if n < 0 {
			return nil, ErrMiss
		}
		buf := make([]byte, n+2)
		if _, err := io.ReadFull(br, buf); err != nil {
			return nil, err
		}
		return buf[:n], nil
	case '*':
		n, err := strconv.Atoi(payload)
		if err != nil {
			return nil, err
		}
		if n < 0 {
			return nil, ErrMiss
		}
		items := make([]any, n)
		for i := 0; i < n; i++ {
			v, err := readRESP(br)
			if err != nil && !errors.Is(err, ErrMiss) {
				return nil, err
			}
			items[i] = v
		}
		return items, nil
	default:
		return nil, fmt.Errorf("unknown RESP prefix %q", prefix)
	}
}

func (c *RedisClient) Ping(ctx context.Context) error {
	_, err := c.do(ctx, "PING")
	return err
}

func (c *RedisClient) Get(ctx context.Context, key string) ([]byte, error) {
	v, err := c.do(ctx, "GET", key)
	if err != nil {
		return nil, err
	}
	b, ok := v.([]byte)
	if !ok {
		return nil, ErrMiss
	}
	return b, nil
}

func (c *RedisClient) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	secs := int(ttl.Seconds())
	if secs < 1 {
		secs = 1
	}
	_, err := c.do(ctx, "SET", key, string(value), "EX", strconv.Itoa(secs))
	return err
}

func (c *RedisClient) Delete(ctx context.Context, key string) error {
	_, err := c.do(ctx, "DEL", key)
	return err
}

// tokenBucketLua implements an atomic continuous-refill token bucket in Redis
// matching Mathua's in-process limiter semantics across all web replicas.
const tokenBucketLua = `
local key = KEYS[1]
local rate = tonumber(ARGV[1])
local burst = tonumber(ARGV[2])
local interval_ms = tonumber(ARGV[3])
local now_ms = tonumber(ARGV[4])
local ttl_sec = tonumber(ARGV[5])

local data = redis.call("HMGET", key, "tokens", "ts")
local tokens = tonumber(data[1])
local ts = tonumber(data[2])

if not tokens or not ts then
  tokens = burst - 1
  redis.call("HSET", key, "tokens", tokens, "ts", now_ms)
  redis.call("EXPIRE", key, ttl_sec)
  return 1
end

local elapsed = now_ms - ts
if elapsed > 0 then
  tokens = math.min(burst, tokens + (elapsed * rate / interval_ms))
end

if tokens < 1 then
  redis.call("HSET", key, "tokens", tokens, "ts", now_ms)
  redis.call("EXPIRE", key, ttl_sec)
  return 0
end

tokens = tokens - 1
redis.call("HSET", key, "tokens", tokens, "ts", now_ms)
redis.call("EXPIRE", key, ttl_sec)
return 1
`

// AllowTokenBucket runs an atomic distributed token-bucket check in Redis.
func (c *RedisClient) AllowTokenBucket(ctx context.Context, key string, rate, burst int, interval time.Duration, now time.Time) (bool, error) {
	intervalMs := interval.Milliseconds()
	if intervalMs < 1 {
		intervalMs = 1
	}
	ttlSec := int((interval.Seconds() * 2) + 60)
	if ttlSec < 60 {
		ttlSec = 60
	}
	v, err := c.do(ctx,
		"EVAL", tokenBucketLua, "1", key,
		strconv.Itoa(rate),
		strconv.Itoa(burst),
		strconv.FormatInt(intervalMs, 10),
		strconv.FormatInt(now.UnixMilli(), 10),
		strconv.Itoa(ttlSec),
	)
	if err != nil {
		return false, err
	}
	n, ok := v.(int64)
	if !ok {
		return false, errors.New("unexpected redis eval result")
	}
	return n == 1, nil
}

// incrementWindowLua atomically increments a fixed-window counter and sets its
// expiry on creation so an abuse key cannot live forever.
const incrementWindowLua = `
local count = redis.call("INCR", KEYS[1])
if count == 1 then
  redis.call("PEXPIRE", KEYS[1], ARGV[1])
elseif redis.call("PTTL", KEYS[1]) < 0 then
  redis.call("PEXPIRE", KEYS[1], ARGV[1])
end
return count
`

// IncrementWindow increments a fixed-window counter in Redis and returns the
// new count. The window starts at the first increment and expires by TTL.
func (c *RedisClient) IncrementWindow(ctx context.Context, key string, window time.Duration) (int64, error) {
	windowMs := window.Milliseconds()
	if windowMs < 1 {
		windowMs = 1
	}
	v, err := c.do(ctx, "EVAL", incrementWindowLua, "1", key, strconv.FormatInt(windowMs, 10))
	if err != nil {
		return 0, err
	}
	n, ok := v.(int64)
	if !ok {
		return 0, errors.New("unexpected redis eval result")
	}
	return n, nil
}

// acquireLeaseLua atomically prunes expired leases, checks per-user and global
// limits and records a new expiring lease. A crashed process therefore stops
// holding capacity after the lease TTL instead of leaking permits forever.
const acquireLeaseLua = `
local global_key = KEYS[1]
local user_key = KEYS[2]
local now_ms = tonumber(ARGV[1])
local expires_ms = tonumber(ARGV[2])
local max_user = tonumber(ARGV[3])
local max_global = tonumber(ARGV[4])
local token = ARGV[5]
local key_ttl_ms = tonumber(ARGV[6])

redis.call("ZREMRANGEBYSCORE", user_key, "-inf", now_ms)
if max_global > 0 then
  redis.call("ZREMRANGEBYSCORE", global_key, "-inf", now_ms)
end
if max_user > 0 and redis.call("ZCARD", user_key) >= max_user then
  return 0
end
if max_global > 0 and redis.call("ZCARD", global_key) >= max_global then
  return 0
end
redis.call("ZADD", user_key, expires_ms, token)
redis.call("PEXPIRE", user_key, key_ttl_ms)
if max_global > 0 then
  redis.call("ZADD", global_key, expires_ms, token)
  redis.call("PEXPIRE", global_key, key_ttl_ms)
end
return 1
`

// AcquireLease claims one in-flight concurrency permit shared across replicas.
func (c *RedisClient) AcquireLease(ctx context.Context, globalKey, userKey, token string, maxPerUser, maxGlobal int, now time.Time, lease time.Duration) (bool, error) {
	if strings.TrimSpace(token) == "" {
		return false, errors.New("lease token required")
	}
	leaseMs := lease.Milliseconds()
	if leaseMs < 1 {
		leaseMs = 1
	}
	keyTTLMs := leaseMs + 5000
	expires := now.Add(lease).UnixMilli()
	v, err := c.do(ctx,
		"EVAL", acquireLeaseLua, "2", globalKey, userKey,
		strconv.FormatInt(now.UnixMilli(), 10),
		strconv.FormatInt(expires, 10),
		strconv.Itoa(maxPerUser),
		strconv.Itoa(maxGlobal),
		token,
		strconv.FormatInt(keyTTLMs, 10),
	)
	if err != nil {
		return false, err
	}
	n, ok := v.(int64)
	if !ok {
		return false, errors.New("unexpected redis eval result")
	}
	return n == 1, nil
}

// releaseLeaseLua removes a permit by token and deletes empty keys.
const releaseLeaseLua = `
local removed = 0
removed = removed + redis.call("ZREM", KEYS[1], ARGV[1])
removed = removed + redis.call("ZREM", KEYS[2], ARGV[1])
if redis.call("ZCARD", KEYS[1]) == 0 then
  redis.call("DEL", KEYS[1])
end
if redis.call("ZCARD", KEYS[2]) == 0 then
  redis.call("DEL", KEYS[2])
end
return removed
`

// ReleaseLease releases a previously acquired shared permit.
func (c *RedisClient) ReleaseLease(ctx context.Context, globalKey, userKey, token string) error {
	if strings.TrimSpace(token) == "" {
		return nil
	}
	_, err := c.do(ctx, "EVAL", releaseLeaseLua, "2", globalKey, userKey, token)
	return err
}
