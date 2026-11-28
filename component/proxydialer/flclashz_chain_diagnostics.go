package proxydialer

import (
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	C "github.com/metacubex/mihomo/constant"
)

// ChainDialObservation describes a dial attempt, not a proven end-to-end
// application handshake. Lazy transports may report success before the
// chained server replies. Never use these observations alone to change routes.
type ChainDialObservation struct {
	Group string
	Target string
	Network string
	Chains []string
	Started time.Time
	Duration time.Duration
	DialSucceeded bool
}

type chainObservationBuffer struct {
	mu sync.Mutex
	ring [256]ChainDialObservation
	next, count int
}

var chainObservations atomic.Pointer[chainObservationBuffer]

// EnableChainDiagnostics is explicitly opt-in. Re-enable clears old events;
// in-flight attempts retain their old generation and cannot refill it.
func EnableChainDiagnostics(enabled bool) {
	var buffer *chainObservationBuffer
	if enabled { buffer = &chainObservationBuffer{} }
	chainObservations.Store(buffer)
}

func ChainDiagnosticsSnapshot() []ChainDialObservation {
	b := chainObservations.Load()
	if b == nil { return []ChainDialObservation{} }
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]ChainDialObservation, 0, b.count)
	for i := 0; i < b.count; i++ {
		item := b.ring[(b.next+len(b.ring)-1-i)%len(b.ring)]
		item.Chains = slices.Clone(item.Chains)
		out = append(out,item)
	}
	return out
}

func chainLabel(s string) string {
	if len(s)>256 { s=s[:256] }
	return strings.Clone(strings.ToValidUTF8(s,""))
}

func beginChainObservation(group, target, network string) func(any, error) {
	b := chainObservations.Load()
	if b == nil { return nil }
	start := time.Now()
	return func(conn any, err error) {
		item := ChainDialObservation{Group: chainLabel(group), Target: chainLabel(target),
			Network: chainLabel(network), Started: start, Duration: time.Since(start), DialSucceeded: err == nil}
		if c, ok := conn.(C.Connection); ok && err == nil {
			chain := c.Chains()
			if len(chain) > 16 {
				chain = chain[:16]
			}
			for _, label := range chain {
				item.Chains = append(item.Chains, chainLabel(label))
			}
		}
		b.mu.Lock()
		defer b.mu.Unlock()
		b.ring[b.next] = item
		b.next = (b.next+1)%len(b.ring)
		if b.count<len(b.ring) { b.count++ }
	}
}
