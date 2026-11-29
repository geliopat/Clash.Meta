package dns

import (
	"strconv"
	"sync"
	"time"

	"github.com/metacubex/mihomo/common/lru"
	D "github.com/miekg/dns"
)

// cacheGeneration serializes cache writes with network reset. Old requests
// may finish for their original callers but cannot repopulate a cleared cache.
type cacheGeneration struct {
	mu sync.Mutex
	value uint64
	upstreams *lru.LruCache[string, string]
}

func (g *cacheGeneration) snapshot() uint64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.value
}

func (g *cacheGeneration) commit(epoch uint64, write func()) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.value == epoch {
		write()
	}
}

// reset advances the generation and clears its state in one critical section.
func (g *cacheGeneration) reset(clear func()) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.value++
	clear()
}

func (r *Resolver) clearNetworkCache() {
	r.networkGeneration.reset(func() {
		if r.cache != nil {
			r.cache.Clear()
		}
		r.networkGeneration.upstreams = nil
	})
}

func generationQueryKey(epoch uint64, question string) string {
	return strconv.FormatUint(epoch, 10) + ":" + question
}

// readNetworkCache takes the cached answer and its attribution in one generation.
func (r *Resolver) readNetworkCache(q D.Question) (uint64, *D.Msg, time.Time, bool, string) {
	g := &r.networkGeneration
	g.mu.Lock()
	defer g.mu.Unlock()
	msg, expiry, hit := getMsgFromCache(r.cache, q)
	var upstream string
	if hit && g.upstreams != nil {
		upstream, _ = g.upstreams.Get(q.String())
	}
	return g.value, msg, expiry, hit, upstream
}

// storeNetworkCache only attributes answers that were actually stored.
func (r *Resolver) storeNetworkCache(epoch uint64, q D.Question, msg *D.Msg, upstream string) {
	g := &r.networkGeneration
	g.commit(epoch, func() {
		if !putMsgToCache(r.cache, q, msg) {
			return
		}
		if g.upstreams == nil && upstream != "" {
			g.upstreams = lru.New[string, string](lru.WithSize[string, string](4096))
		}
		if g.upstreams != nil {
			if upstream == "" {
				g.upstreams.Delete(q.String())
			} else {
				g.upstreams.Set(q.String(), upstream)
			}
		}
	})
}
