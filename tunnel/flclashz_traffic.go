package tunnel

import (
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/tunnel/statistic"
)

func init() {
	statistic.IsDirect = func(name string) bool {
		if proxy, ok := AllProxies()[name]; ok {
			return proxy.Type() == C.Direct
		}
		return name == "DIRECT"
	}
}
