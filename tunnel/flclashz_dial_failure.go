package tunnel

import C "github.com/metacubex/mihomo/constant"

// DialFailureNotify hears of a connection the tunnel gave up dialing, after
// its last retry. The connection never reaches the statistic Manager.
type DialFailureNotify func(metadata *C.Metadata, rule C.Rule, proxy C.Proxy, err error)

var DefaultDialFailureNotify DialFailureNotify

func notifyDialFailure(metadata *C.Metadata, rule C.Rule, proxy C.Proxy, err error) {
	if DefaultDialFailureNotify != nil {
		DefaultDialFailureNotify(metadata, rule, proxy, err)
	}
}
