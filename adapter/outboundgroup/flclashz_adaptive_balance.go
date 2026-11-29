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

// Cache only immutable measurements for a short interval; the actual
// availability and UDP capability are checked on each selection.
func strategyAdaptiveBalance(url string) strategyFn {
	type candidate struct {
		proxy C.Proxy
		score float64
		measured bool
	}
	var mu sync.Mutex
	var next uint64
	var expires time.Time
	var cached []candidate
	fallback := strategyRoundRobin(url)
	return func(proxies []C.Proxy, metadata *C.Metadata, touch bool) C.Proxy {
		now := time.Now()
		mu.Lock()
		defer mu.Unlock()
		refresh := !now.Before(expires) || len(cached) != len(proxies)
		if !refresh {
			for i,p := range proxies {
				if !sameChainMember(cached[i].proxy,p) {
					refresh = true
					break
				}
			}
		}
		if refresh {
			// Clear the old tail before shrinking: its proxy references otherwise
			// retain replaced provider adapters for the lifetime of the group.
			if cap(cached) < len(proxies) {
				cached = make([]candidate, len(proxies))
			} else {
				if len(proxies) < len(cached) {
					for i := len(proxies); i < len(cached); i++ {
						cached[i] = candidate{}
					}
				}
				cached = cached[:len(proxies)]
			}
			for i,p := range proxies {
				var history []C.DelayHistory
				if source, ok := p.(interface{ DelayHistoryForTestUrl(string) []C.DelayHistory }); ok {
					history = source.DelayHistoryForTestUrl(url)
				} else {
					history = p.ExtraDelayHistories()[url].History
				}
				score, measured := adaptiveDelayScore(history,now)
				cached[i] = candidate{p,score,measured}
			}
			expires = now.Add(time.Second)
		}
		udp := metadata != nil && metadata.NetWork == C.UDP
		eligible := func(p C.Proxy) bool {
			return p.AliveForTestUrl(url) && (!udp || p.SupportUDP())
		}
		best := math.Inf(1)
		for _,c := range cached {
			if c.measured && eligible(c.proxy) && c.score < best { best = c.score }
		}
		if math.IsInf(best,1) {
			// Preserve the native fallback for TCP. For UDP, prefer a
			// live UDP-capable member rather than a TCP-only fast node.
			if udp {
				for _,p := range proxies { if eligible(p) { return p } }
			}
			return fallback(proxies,metadata,touch)
		}
		limit := best+math.Max(10,best*0.15)
		count := 0
		for _,c := range cached {
			if c.measured && c.score <= limit && eligible(c.proxy) { count++ }
		}
		if count==0 { return fallback(proxies,metadata,touch) }
		index := next%uint64(count)
		if touch { next++ }
		for _,c := range cached {
			if c.measured && c.score <= limit && eligible(c.proxy) {
				if index==0 { return c.proxy }
				index--
			}
		}
		// Availability may change during the scan.
		return fallback(proxies,metadata,touch)
	}
}
