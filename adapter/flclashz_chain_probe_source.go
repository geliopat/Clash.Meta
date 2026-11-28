package adapter

import (
	"errors"
	"reflect"

	"github.com/metacubex/mihomo/common/yaml"
	"github.com/metacubex/mihomo/component/proxydialer"
	C "github.com/metacubex/mihomo/constant"
)

// Only adapters with a proven original named dialer and a lossless bounded
// copy of their effective definition are offered as active probe owners.
// Do not offer transports that create a separate interface or use UDP as
// their primary transport. No credentials or definitions leave Go.
type chainProbeSource struct {
	raw []byte
	dialer C.Dialer
	tunnel C.Tunnel
	provider string
}

func (p *Proxy) captureChainProbeSource(mapping map[string]any, opt proxyOption) {
	switch mapping["type"] {
	case "vless", "vmess", "trojan", "http", "socks5":
	default:
		return
	}
	group := p.ProxyInfo().DialerProxy
	if group == "" || opt.DialerForAPI != nil {
		return
	}
	source, ok := p.ProxyAdapter.(interface{ ChainProbeDialer() C.Dialer })
	if !ok {
		return
	}
	d := source.ChainProbeDialer()
	if _, ok := proxydialer.NamedDialerIdentity(d, group); !ok {
		return
	}
	raw, err := yaml.Marshal(mapping)
	if err != nil || len(raw) == 0 || len(raw) > 64*1024 {
		return
	}
	var decoded map[string]any
	if yaml.Unmarshal(raw, &decoded) != nil || !reflect.DeepEqual(mapping, decoded) {
		// Do not guess at types or options lost during a round trip.
		return
	}
	p.chainProbe = &chainProbeSource{raw:raw, dialer:d, tunnel:opt.TunnelForAPI, provider:opt.ProviderName}
}

// ChainProbeSource exposes an isolated factory to the trusted host adapter.
// The factory uses the exact effective definition that produced this live
// proxy, including provider overrides, not a profile file read later.
func (p *Proxy) ChainProbeSource() (C.Dialer, func(func(C.Dialer) C.Dialer) (C.Proxy,error), bool) {
	source := p.chainProbe
	if source == nil {
		return nil,nil,false
	}
	return source.dialer, func(bind func(C.Dialer) C.Dialer) (C.Proxy,error) {
		if bind == nil {
			return nil,errors.New("missing chain probe dialer binder")
		}
		d := bind(source.dialer)
		if d == nil {
			return nil,errors.New("missing isolated probe dialer")
		}
		var definition map[string]any
		if err := yaml.Unmarshal(source.raw,&definition); err != nil {
			return nil,err
		}
		return ParseProxy(definition, WithTunnelForAPI(source.tunnel),
			WithProviderName(source.provider), WithDialerForAPI(d))
	},true
}
