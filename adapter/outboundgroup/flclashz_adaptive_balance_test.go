package outboundgroup

import (
	"testing"
	"time"

	C "github.com/metacubex/mihomo/constant"
)

func TestAdaptiveDelayScoreUsesStabilityAndFailures(t *testing.T) {
	now := time.Now()
	history := func(values ...uint16) []C.DelayHistory {
		out := make([]C.DelayHistory, len(values))
		for i, d := range values { out[i] = C.DelayHistory{Time: now, Delay: d} }
		return out
	}
	stable, ok := adaptiveDelayScore(history(75, 75, 75), now)
	if !ok { t.Fatal("stable score missing") }
	unstable, _ := adaptiveDelayScore(history(20, 60, 100), now)
	if stable >= unstable { t.Fatal("unstable path outranked stable path") }
	failed, _ := adaptiveDelayScore(history(10, 10, 0), now)
	if failed <= stable { t.Fatal("failure was not penalized") }
	if _, ok := adaptiveDelayScore(history(0, 65535), now); ok { t.Fatal("invalid samples accepted") }
	if _, ok := adaptiveDelayScore([]C.DelayHistory{{Time: now.Add(-time.Hour), Delay: 5}}, now); ok { t.Fatal("stale sample accepted") }
}
