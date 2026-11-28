package adapter

import (
	"testing"

	"github.com/metacubex/mihomo/component/proxydialer"
	C "github.com/metacubex/mihomo/constant"
)

type boundProbeDialer struct{ C.Dialer }

func TestChainProbeSourceUsesLiveIdentityAndEffectiveDefinition(t *testing.T) {
	mapping := map[string]any{
		"name":"owner", "type":"vless", "server":"backend.example", "port":443,
		"uuid":"01234567-89ab-cdef-0123-456789abcdef", "dialer-proxy":"front",
	}
	owner,err:=ParseProxy(mapping,WithProviderName("provider"))
	if err!=nil {t.Fatal(err)}
	defer owner.Close()
	source,ok:=owner.(interface{ ChainProbeSource() (C.Dialer,func(func(C.Dialer)C.Dialer)(C.Proxy,error),bool) })
	if !ok {t.Fatal("source unavailable")}
	live,factory,ok:=source.ChainProbeSource()
	if !ok {t.Fatal("eligible owner not captured")}
	id,ok:=proxydialer.NamedDialerIdentity(live,"front")
	if !ok {t.Fatal("not the original named dialer")}
	mapping["server"]="other.example"
	probe,err:=factory(func(d C.Dialer)C.Dialer {
		if actual,ok:=proxydialer.NamedDialerIdentity(d,"front");!ok || actual!=id {
			t.Fatal("factory changed original dialer identity")
		}
		return boundProbeDialer{d}
	})
	if err!=nil {t.Fatal(err)}
	defer probe.Close()
	if probe==owner || probe.Addr()!=owner.Addr() || probe.ProxyInfo().DialerProxy!="front" {
		t.Fatal("factory did not clone the effective live owner")
	}
	if _,_,ok:=probe.(*Proxy).ChainProbeSource();ok {t.Fatal("probe recursively retained source")}
}
