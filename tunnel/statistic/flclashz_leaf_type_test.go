package statistic_test

import (
	"net"
	"testing"

	"github.com/metacubex/mihomo/adapter/outbound"
	"github.com/metacubex/mihomo/common/callback"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/tunnel/statistic"
)

func TestNativeTrafficUsesActualLeafTypeEvenWhenNamesCollide(t *testing.T) {
	m := &statistic.Manager{}
	for _, tc := range []struct{ typ C.AdapterType; bytes int64 }{
		{C.Direct, 7}, {C.Shadowsocks, 11},
	} {
		local, remote := net.Pipe()
		leaf := outbound.NewBase(outbound.BaseOption{Name: "same-name", Type: tc.typ})
		conn := callback.NewCloseCallbackConn(outbound.NewConn(local, leaf), func(){})
		tracker := statistic.NewTCPTracker(conn, m, &C.Metadata{}, nil, tc.bytes, 0, true)
		_ = tracker.Close()
		_ = remote.Close()
	}
	if up, _ := m.TotalTraffic(false); up != 18 {
		t.Fatalf("total upload = %d, want 18", up)
	}
	if up, _ := m.TotalTraffic(true); up != 11 {
		t.Fatalf("proxied upload = %d, want 11", up)
	}
}
