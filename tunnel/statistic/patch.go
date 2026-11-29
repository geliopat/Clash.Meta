package statistic

import C "github.com/metacubex/mihomo/constant"

type RequestNotify func(c Tracker)

var DefaultRequestNotify RequestNotify

// IsDirect reports whether the named outbound reaches the destination without
// a proxy. A direct proxy may carry any name, so the tunnel, which knows each
// proxy's type, replaces this name check.
var IsDirect = func(name string) bool { return name == "DIRECT" }

func (m *Manager) TotalTraffic(onlyProxy bool) (up, down int64) {
	if onlyProxy {
		return m.proxyUploadTotal.Load(), m.proxyDownloadTotal.Load()
	}
	return m.uploadTotal.Load(), m.downloadTotal.Load()
}

func (m *Manager) NowTraffic(onlyProxy bool) (up, down int64) {
	if onlyProxy {
		return m.proxyUploadBlip.Load(), m.proxyDownloadBlip.Load()
	}
	return m.uploadBlip.Load(), m.downloadBlip.Load()
}

// Built-in outbounds capture their actual type at connection construction.
// Follow only connection wrappers, never raw sockets. Fall back to the name
// for custom connections without the optional interface.
func isDirectConnection(conn C.Connection) bool {
	name := conn.Chains().Last()
	for i := 0; i < 16 && conn != nil; i++ {
		if typed, ok := conn.(interface{ LeafType() C.AdapterType }); ok {
			return typed.LeafType() == C.Direct
		}
		wrapper, ok := conn.(interface{ Upstream() any })
		if !ok {
			break
		}
		conn, _ = wrapper.Upstream().(C.Connection)
	}
	return IsDirect(name)
}
