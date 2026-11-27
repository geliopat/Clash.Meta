package outboundgroup

import (
	"math"
	"sync"
	"time"

	C "github.com/metacubex/mihomo/constant"
)

// adaptiveDelayScore uses only recent URL-test observations. A failed test
// (zero delay) is not treated as a low-latency success. This is a stability
// heuristic, not a measurement of remote CPU or bandwidth.
func adaptiveDelayScore(history []C.DelayHistory, now time.Time) (float64, bool) {
	var sum, squares float64
	var n, failed int
	for _, h := range history {
		if h.Time.IsZero() || now.Sub(h.Time) > 15*time.Minute || h.Time.After(now) {
			continue
		}
		if h.Delay == 0 || h.Delay == math.MaxUint16 {
			failed++
			continue
		}
		d := float64(h.Delay)
		sum += d
		squares += d*d
		n++
	}
	if n == 0 {
		return 0, false
	}
	mean := sum / float64(n)
	jitter := math.Sqrt(math.Max(0, squares/float64(n)-mean*mean))
	return mean + jitter + 1000*float64(failed)/float64(n+failed), true
}

func strategyAdaptiveBalance(url string) strategyFn {
	var mu sync.Mutex
	var next uint64
	fallback := strategyRoundRobin(url)
	return func(proxies []C.Proxy, metadata *C.Metadata, touch bool) C.Proxy {
		now := time.Now()
		best := math.Inf(1)
		type candidate struct { proxy C.Proxy; score float64 }
		var qualified []candidate
		for _, p := range proxies {
			if !p.AliveForTestUrl(url) {
				continue
			}
			if metadata != nil && metadata.NetWork == C.UDP && !p.SupportUDP() {
				continue
			}
			var history []C.DelayHistory
			if source, ok := p.(interface{ DelayHistoryForTestUrl(string) []C.DelayHistory }); ok {
				history = source.DelayHistoryForTestUrl(url)
			} else {
				history = p.ExtraDelayHistories()[url].History
			}
			score, ok := adaptiveDelayScore(history, now)
			if !ok {
				continue
			}
			if score < best {
				best = score
			}
			qualified = append(qualified, candidate{p, score})
		}
		if len(qualified) == 0 {
			return fallback(proxies, metadata, touch)
		}
		// Distribute among similarly performing measured nodes. Keep prediction
		// calls (touch=false) from advancing the cursor.
		var near []C.Proxy
		for _, c := range qualified {
			if c.score <= best+math.Max(10, best*0.15) {
				near = append(near, c.proxy)
			}
		}
		mu.Lock()
		defer mu.Unlock()
		p := near[next%uint64(len(near))]
		if touch {
			next++
		}
		return p
	}
}
