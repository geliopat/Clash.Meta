package outboundgroup

import (
	"context"
	"encoding/pem"
	"errors"
	"net"
	stdhttp "net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/mihomo/adapter"
	"github.com/metacubex/mihomo/adapter/outbound"
	"github.com/metacubex/mihomo/component/ca"
	"github.com/metacubex/mihomo/component/proxydialer"
	C "github.com/metacubex/mihomo/constant"
	P "github.com/metacubex/mihomo/constant/provider"
)

type chainTestProxy struct {
	C.Proxy
	name, addr, group string
	kind C.AdapterType
	dial func(context.Context,*C.Metadata)(C.Conn,error)
	closed atomic.Bool
}
func (p *chainTestProxy) Name() string { return p.name }
func (p *chainTestProxy) Addr() string { return p.addr }
func (p *chainTestProxy) Type() C.AdapterType { return p.kind }
func (p *chainTestProxy) ProxyInfo() C.ProxyInfo { return C.ProxyInfo{DialerProxy:p.group} }
func (p *chainTestProxy) AliveForTestUrl(string) bool { return true }
func (p *chainTestProxy) DialContext(ctx context.Context,m *C.Metadata)(C.Conn,error) { return p.dial(ctx,m) }
func (p *chainTestProxy) Close() error { p.closed.Store(true);return nil }

type chainTestTunnel struct { C.Tunnel; proxies map[string]C.Proxy }
func (t *chainTestTunnel) Proxies() map[string]C.Proxy { return t.proxies }

func TestChainHealthScopeAndExpiry(t *testing.T) {
	a:=&chainTestProxy{name:"A",kind:C.Vless}
	b:=&chainTestProxy{name:"B",kind:C.Vless}
	sameName:=&chainTestProxy{name:"B",kind:C.Vless}
	direct:=&chainTestProxy{name:"DIRECT",kind:C.Direct}
	now:=time.Now()
	h:=chainHealthState{enabled:true,epoch:1}
	target:="server.example:443"
	members:=[]C.Proxy{a,b,direct}
	alive:=func(C.Proxy)bool{return true}
	h.publish(1,target,[]C.Proxy{b,direct},[]C.Proxy{a},now)
	if h.choose(target,a,members,now,alive)!=b { t.Fatal("known-good alternative not selected") }
	if h.choose("other.example:443",a,members,now,alive)!=a { t.Fatal("evidence leaked into other target") }
	if h.choose(target,a,[]C.Proxy{a,sameName,direct},now,alive)!=a { t.Fatal("stale member or DIRECT selected") }
	if h.choose(target,a,members,now.Add(2*time.Minute),alive)!=a { t.Fatal("expired evidence applied") }
	h.publish(1,target,nil,[]C.Proxy{a,b},now)
	if h.choose(target,a,members,now,alive)!=a { t.Fatal("all-fail evidence applied") }
	h.epoch++
	h.publish(1,target,[]C.Proxy{b},[]C.Proxy{a},now)
	if h.choose(target,a,members,now,alive)!=a { t.Fatal("old generation applied") }
}

func TestChainHealthIsolatedHTTPSProbeAndScopedSwitch(t *testing.T) {
	server:=httptest.NewTLSServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter,r *stdhttp.Request){
		if r.Method!=stdhttp.MethodHead { t.Error("unexpected method") }
		w.WriteHeader(204)
	}))
	defer server.Close()
	cert:=pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:server.Certificate().Raw})
	if err:=ca.AddCertificate(string(cert));err!=nil { t.Fatal(err) }
	t.Cleanup(ca.ResetCertificate)
	target:="backend.example:443"
	bad:=&chainTestProxy{name:"bad",kind:C.Vless,dial:func(context.Context,*C.Metadata)(C.Conn,error){return nil,C.ErrNotSupport}}
	good:=&chainTestProxy{name:"good",kind:C.Vless}
	good.dial=func(ctx context.Context,m *C.Metadata)(C.Conn,error){
		if m.RemoteAddress()!=target {return nil,C.ErrNotSupport}
		raw,err:=(&net.Dialer{}).DialContext(ctx,"tcp",server.Listener.Addr().String())
		if err!=nil{return nil,err}
		return outbound.NewConn(raw,outbound.NewBase(outbound.BaseOption{Name:good.name,Type:C.Vless})),nil
	}
	provider:=&fakeProvider{name:"members",proxies:[]C.Proxy{bad,good}}
	lb,err:=NewLoadBalance(GroupCommonOption{Name:"Front",URL:testUrl},LoadBalanceOption{Strategy:"round-robin"},bad,[]P.ProxyProvider{provider})
	if err!=nil {t.Fatal(err)}
	lb.strategyFn=func([]C.Proxy,*C.Metadata,bool)C.Proxy{return bad}
	lb.SetChainHealthEnabled(true)
	tunnel:=&chainTestTunnel{proxies:map[string]C.Proxy{"Front":adapter.NewProxy(lb)}}
	named:=proxydialer.NewByName("Front",tunnel)
	owner:=&chainTestProxy{name:"live",addr:target,group:"Front",kind:C.Vless}
	var isolated []*chainTestProxy
	factory:=func(bind func(C.Dialer)C.Dialer)(C.Proxy,error){
		p:=&chainTestProxy{name:"probe",addr:target,group:"Front",kind:C.Vless}
		d:=bind(named)
		p.dial=func(_ context.Context,_ *C.Metadata)(C.Conn,error){
			// Simulate XHTTP creating a separate transport context.
			raw,err:=d.DialContext(context.Background(),"tcp",target)
			if err!=nil{return nil,err}
			return outbound.NewConn(raw,outbound.NewBase(outbound.BaseOption{Name:"probe",Type:C.Vless})),nil
		}
		isolated=append(isolated,p)
		return p,nil
	}
	ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
	defer cancel()
	got,err:=lb.ProbeChain(ctx,owner,factory,server.URL,204)
	if err!=nil {t.Fatal(err)}
	if len(got)!=2 || !got[0].Verified || got[0].Healthy || !got[1].Verified || !got[1].Healthy {
		t.Fatalf("unexpected probe evidence: %+v",got)
	}
	for _,p:=range isolated {if !p.closed.Load(){t.Fatal("probe owner leaked")}}
	if owner.closed.Load(){t.Fatal("live owner closed")}
	conn,err:=named.DialContext(ctx,"tcp",target)
	if err!=nil {t.Fatalf("new chain did not switch to good member: %v",err)}
	_ = conn.Close()
	m:=&C.Metadata{NetWork:C.TCP,Type:C.INNER}
	_ = m.SetRemoteAddress(target)
	if _,err:=lb.DialContext(ctx,m);!errors.Is(err,C.ErrNotSupport){t.Fatal("normal traffic switched without named-dial marker")}
	if _,err:=named.DialContext(ctx,"tcp","other.example:443");!errors.Is(err,C.ErrNotSupport){t.Fatal("another target switched")}
	lb.SetChainHealthEnabled(false)
	if _,err:=named.DialContext(ctx,"tcp",target);!errors.Is(err,C.ErrNotSupport){t.Fatal("disabled health changed routing")}
}
