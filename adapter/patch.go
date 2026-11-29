package adapter

import C "github.com/metacubex/mihomo/constant"

// The instance and exact history record let the host reject events from a
// replaced profile/provider even when the new proxy has the same name.
type UrlTestCheck func(proxy *Proxy, url string, record C.DelayHistory, timedOut bool)

var UrlTestHook UrlTestCheck
