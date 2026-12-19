package server

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/chuma-beep/mathua/internal/auth"
)

const (
	redisOpTimeout       = 250 * time.Millisecond
	redisFailureCooldown = 5 * time.Second
	redisWarnInterval    = time.Minute
)

// redisCircuit short-circuits shared Redis calls for a few seconds after an
// error so a Redis outage falls back to local guards without adding latency or
// log lines to every request. Recovery only takes one probe per cooldown.
type redisCircuit struct {
	downUntil atomic.Int64
	lastWarn  atomic.Int64
}

func (c *redisCircuit) allow(now time.Time) bool {
	until := c.downUntil.Load()
	return until == 0 || now.UnixNano() >= until
}

func (c *redisCircuit) fail(scope string, err error) {
	now := time.Now()
	c.downUntil.Store(now.Add(redisFailureCooldown).UnixNano())
	prev := c.lastWarn.Load()
	nowN := now.UnixNano()
	if prev == 0 || nowN-prev >= int64(redisWarnInterval) {
		if c.lastWarn.CompareAndSwap(prev, nowN) {
			log.Printf("warning: %s shared Redis unavailable (%v); using local fallback", scope, err)
		}
	}
}

var guardIdentityHashOnce sync.Once
var guardIdentityHashKey []byte

func guardIdentitySubkey() []byte {
	guardIdentityHashOnce.Do(func() {
		guardIdentityHashKey = auth.DeriveSubkey("redis-identity-hash-v1")
	})
	return guardIdentityHashKey
}

// hashedIdentityKey replaces an identity (student, guest or client address)
// with a domain-separated keyed token before it becomes a Redis key. A plain
// hash of an IPv4 address is reversible by enumeration; the HMAC key comes
// from the application's shared secret so replicas produce identical tokens
// without sending raw identities or a reversible hash to the Redis provider.
// The raw identity never leaves the process.
func hashedIdentityKey(domain, identity string) string {
	h := hmac.New(sha256.New, guardIdentitySubkey())
	h.Write([]byte(domain))
	h.Write([]byte{0})
	h.Write([]byte(identity))
	return hex.EncodeToString(h.Sum(nil))
}

var leaseTokenSeq atomic.Uint64

func newLeaseToken() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err == nil {
		return hex.EncodeToString(buf[:])
	}
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), leaseTokenSeq.Add(1))
}
