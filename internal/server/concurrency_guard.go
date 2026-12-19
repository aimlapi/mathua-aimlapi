package server

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/chuma-beep/mathua/internal/cache"
)

const defaultConcurrencyLeaseTTL = 3 * time.Minute

// userConcurrencyGuard bounds the number of simultaneous slow in-flight
// requests (such as Socratic Tutor LLM turns or syllabus uploads) per
// authenticated learner so one caller cannot starve shared web goroutines.
type userConcurrencyGuard struct {
	mu           sync.Mutex
	maxInFly     int
	maxGlobal    int
	activeGlobal int
	active       map[string]int

	redis    *cache.RedisClient
	name     string
	now      func() time.Time
	leaseTTL time.Duration
	newToken func() string
	circuit  redisCircuit
}

type concurrencyLease struct {
	key    string
	token  string
	shared bool
}

func newUserConcurrencyGuard(maxPerUser int) *userConcurrencyGuard {
	return newUserConcurrencyGuardWithGlobal(maxPerUser, 0)
}

func newUserConcurrencyGuardWithGlobal(maxPerUser, maxGlobal int) *userConcurrencyGuard {
	if maxPerUser < 1 {
		maxPerUser = 3
	}
	return &userConcurrencyGuard{
		maxInFly:  maxPerUser,
		maxGlobal: maxGlobal,
		active:    make(map[string]int),
		name:      "slow",
		now:       time.Now,
		leaseTTL:  defaultConcurrencyLeaseTTL,
		newToken:  newLeaseToken,
	}
}

// attachRedis makes the guard enforce per-user and global limits across
// replicas with expiring Redis leases. Local counters stay as fallback.
func (g *userConcurrencyGuard) attachRedis(name string, client *cache.RedisClient) {
	if g == nil || client == nil {
		return
	}
	if name == "" {
		name = "slow"
	}
	g.name = name
	g.redis = client
}

func (g *userConcurrencyGuard) redisKeys(identity string) (globalKey, userKey string) {
	name := g.name
	if name == "" {
		name = "slow"
	}
	prefix := cache.RedisPrefix() + "conc:" + name + ":"
	return prefix + "global", prefix + "user:" + hashedIdentityKey("conc:"+name+":user", identity)
}

func (g *userConcurrencyGuard) clock() time.Time {
	if g.now != nil {
		return g.now()
	}
	return time.Now()
}

func (g *userConcurrencyGuard) leaseDuration() time.Duration {
	if g.leaseTTL > 0 {
		return g.leaseTTL
	}
	return defaultConcurrencyLeaseTTL
}

func (g *userConcurrencyGuard) nextToken() string {
	if g.newToken != nil {
		return g.newToken()
	}
	return newLeaseToken()
}

// acquire is the local in-process acquisition path.
func (g *userConcurrencyGuard) acquire(key string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.maxGlobal > 0 && g.activeGlobal >= g.maxGlobal {
		return false
	}
	if g.active[key] >= g.maxInFly {
		return false
	}
	g.active[key]++
	if g.maxGlobal > 0 {
		g.activeGlobal++
	}
	return true
}

// release is the local in-process release path.
func (g *userConcurrencyGuard) release(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if n := g.active[key]; n <= 1 {
		delete(g.active, key)
	} else {
		g.active[key] = n - 1
	}
	if g.maxGlobal > 0 && g.activeGlobal > 0 {
		g.activeGlobal--
	}
}

func (g *userConcurrencyGuard) acquireLease(key string) (concurrencyLease, bool) {
	if g.redis != nil && g.circuit.allow(time.Now()) {
		token := g.nextToken()
		globalKey, userKey := g.redisKeys(key)
		ctx, cancel := context.WithTimeout(context.Background(), redisOpTimeout)
		ok, err := g.redis.AcquireLease(ctx, globalKey, userKey, token, g.maxInFly, g.maxGlobal, g.clock(), g.leaseDuration())
		cancel()
		if err == nil {
			if !ok {
				return concurrencyLease{}, false
			}
			return concurrencyLease{key: key, token: token, shared: true}, true
		}
		g.circuit.fail("slow concurrency guard", err)
	}
	if !g.acquire(key) {
		return concurrencyLease{}, false
	}
	return concurrencyLease{key: key}, true
}

func (g *userConcurrencyGuard) releaseLease(lease concurrencyLease) {
	if !lease.shared {
		g.release(lease.key)
		return
	}
	globalKey, userKey := g.redisKeys(lease.key)
	ctx, cancel := context.WithTimeout(context.Background(), redisOpTimeout)
	err := g.redis.ReleaseLease(ctx, globalKey, userKey, lease.token)
	cancel()
	if err != nil {
		// The permit expires with its lease TTL, so a failed release is not
		// permanent. Log sparsely and reopen the local fallback path.
		g.circuit.fail("slow concurrency guard", err)
	}
}

func (g *userConcurrencyGuard) middleware(ipHeader string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := requestIdentityKey(r, ipHeader)
		lease, ok := g.acquireLease(key)
		if !ok {
			w.Header().Set("Retry-After", "2")
			writeError(w, "too many concurrent requests in flight; wait for one to finish", http.StatusTooManyRequests)
			return
		}
		defer g.releaseLease(lease)
		next(w, r)
	}
}

// middlewareForPaths applies per-user concurrency bounds to non-GET requests
// whose URL path ends with one of the listed slow suffixes (such as OCR
// uploads, URL fetches or AI calls), leaving fast idempotent DB writes and GET
// reads unthrottled.
func (g *userConcurrencyGuard) middlewareForPaths(ipHeader string, suffixes []string, next http.HandlerFunc) http.HandlerFunc {
	guarded := g.middleware(ipHeader, next)
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next(w, r)
			return
		}
		for _, suffix := range suffixes {
			if len(r.URL.Path) >= len(suffix) && r.URL.Path[len(r.URL.Path)-len(suffix):] == suffix {
				guarded(w, r)
				return
			}
		}
		next(w, r)
	}
}
