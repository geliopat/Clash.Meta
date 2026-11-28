package dns

import (
	"strconv"
	"sync"
)

// cacheGeneration serializes cache writes with network reset. Old requests
// may finish for their original callers but cannot repopulate a cleared cache.
type cacheGeneration struct {
	mu sync.Mutex
	value uint64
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
	})
}

func generationQueryKey(epoch uint64, question string) string {
	return strconv.FormatUint(epoch, 10) + ":" + question
}
