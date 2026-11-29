package statistic_test

import (
	"net"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/metacubex/mihomo/adapter/outbound"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/tunnel/statistic"
)

func TestClosedFlowHistoryOptInBoundedAndDetached(t *testing.T) {
	m := &statistic.Manager{}
	track := func(name string, bytes int64) string {
		local, remote := net.Pipe()
		defer remote.Close()
		leaf := outbound.NewDirectWithOption(outbound.DirectOption{Name: name})
		tracker := statistic.NewTCPTracker(outbound.NewConn(local, leaf), m,
			&C.Metadata{Host: "private.example"}, nil, bytes, bytes+1, true)
		id := tracker.ID()
		// Multiple concurrent close/removal requests must not duplicate entries.
		var wg sync.WaitGroup
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func() { defer wg.Done(); m.Leave(tracker) }()
		}
		wg.Wait()
		_ = tracker.Close()
		return id
	}
	track("disabled", 1)
	if len(m.ClosedFlowHistory()) != 0 {
		t.Fatal("history enabled by default")
	}
	if err := m.SetClosedFlowHistoryCapacity(statistic.MaxClosedFlowHistory+1); err == nil {
		t.Fatal("unbounded capacity accepted")
	}
	if err := m.SetClosedFlowHistoryCapacity(2); err != nil {
		t.Fatal(err)
	}
	track("evicted", 2)
	second := track("second", 3)
	third := track(strings.Repeat("界", 100), 4)
	got := m.ClosedFlowHistory()
	if len(got) != 2 || got[0].ID != third || got[1].ID != second {
		t.Fatalf("unexpected ring: %+v", got)
	}
	if got[0].Upload != 4 || got[0].Download != 5 ||
		len(got[0].Chains) != 1 || len(got[0].Chains[0]) > 128 || !utf8.ValidString(got[0].Chains[0]) {
		t.Fatalf("invalid snapshot: %+v", got[0])
	}
	got[0].Chains[0] = "mutated"
	if m.ClosedFlowHistory()[0].Chains[0] == "mutated" {
		t.Fatal("snapshot aliases retained history")
	}
	if err := m.SetClosedFlowHistoryCapacity(0); err != nil {
		t.Fatal(err)
	}
	track("disabled again", 5)
	if len(m.ClosedFlowHistory()) != 0 {
		t.Fatal("disable did not clear history")
	}
}
