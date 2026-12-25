package quality

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
)

type CacheStats struct {
	Hits   int `json:"hits"`
	Misses int `json:"misses"`
	Size   int `json:"size"`
}

// Evaluator caches verdicts by content and policy version. The deterministic
// layer is cheap, but the same audit and admin views request the same verdicts
// repeatedly and cached semantic/deep results must never be recomputed with a
// different policy version silently.
type Evaluator struct {
	mu    sync.Mutex
	cache map[string]Result
	hits  int
	miss  int
	opts  Options
}

func NewEvaluator(opts Options) *Evaluator {
	return &Evaluator{cache: map[string]Result{}, opts: opts}
}

func (e *Evaluator) WithOptions(opts Options) {
	e.mu.Lock()
	e.opts = opts
	e.mu.Unlock()
}

func cacheKey(item Item) string {
	cp := item
	// Facts map order is not stable in JSON, so encode through a canonical
	// wrapper after setting the policy version.
	b, _ := json.Marshal(struct {
		V    string `json:"v"`
		Item Item   `json:"item"`
	}{PolicyVersion, cp})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func (e *Evaluator) Evaluate(item Item) Result {
	return e.EvaluateWithOptions(item, e.opts)
}

// EvaluateWithOptions evaluates with an explicit option set and caches under a
// key that distinguishes grading and deep-verification availability.
func (e *Evaluator) EvaluateWithOptions(item Item, opts Options) Result {
	key := cacheKey(item) + fmt.Sprintf("|s=%t|g=%t|d=%t", opts.SkipGrading, opts.Grade != nil, opts.Deep != nil)
	e.mu.Lock()
	if res, ok := e.cache[key]; ok {
		e.hits++
		e.mu.Unlock()
		res.Cached = true
		return res
	}
	e.miss++
	e.mu.Unlock()

	res := Evaluate(item, opts)
	e.mu.Lock()
	e.cache[key] = res
	e.mu.Unlock()
	return res
}

func (e *Evaluator) Stats() CacheStats {
	e.mu.Lock()
	defer e.mu.Unlock()
	return CacheStats{Hits: e.hits, Misses: e.miss, Size: len(e.cache)}
}

func (e *Evaluator) Clear() {
	e.mu.Lock()
	e.cache = map[string]Result{}
	e.hits, e.miss = 0, 0
	e.mu.Unlock()
}
