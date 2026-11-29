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
func (p *chainTestProxy) LastDelayForTestUrl(string) uint16 { return 10 }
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
	target:=chainHealthKey{endpoint:"server.example:443",owner:1}
	members:=[]C.Proxy{a,b,direct}
	alive:=func(C.Proxy)bool{return true}
	h.publish(1,target,[]C.Proxy{b,direct},[]C.Proxy{a},now)
	if h.choose(target,a,members,now,alive)!=b { t.Fatal("known-good alternative not selected") }
	if h.choose(chainHealthKey{endpoint:"other.example:443",owner:1},a,members,now,alive)!=a { t.Fatal("evidence leaked into other target") }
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
	got,err:=lb.ProbeChain(ctx,owner,named,factory,server.URL,204)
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
	otherOwner:=proxydialer.NewByName("Front",tunnel)
	if _,err:=otherOwner.DialContext(ctx,"tcp",target);!errors.Is(err,C.ErrNotSupport){t.Fatal("same endpoint leaked evidence to another owner")}
	lb.SetChainHealthEnabled(false)
	if _,err:=named.DialContext(ctx,"tcp",target);!errors.Is(err,C.ErrNotSupport){t.Fatal("disabled health changed routing")}
}

func TestChainHealthAutomaticGroupsRespectManualSelection(t *testing.T) {
	target := "backend.example:443"
	bad := &chainTestProxy{name:"bad",kind:C.Vless,dial:func(context.Context,*C.Metadata)(C.Conn,error){return nil,C.ErrNotSupport}}
	good := &chainTestProxy{name:"good",kind:C.Vless,dial:func(context.Context,*C.Metadata)(C.Conn,error){
		left,right:=net.Pipe()
		_ = right.Close()
		return outbound.NewConn(left,outbound.NewBase(outbound.BaseOption{Name:"good",Type:C.Vless})),nil
	}}
	members := []P.ProxyProvider{&fakeProvider{name:"p",proxies:[]C.Proxy{bad,good}}}
	opt := GroupCommonOption{Name:"Front",URL:testUrl}
	u,err:=NewURLTest(opt,URLTestOption{},bad,members)
	if err!=nil {t.Fatal(err)}
	f,err:=NewFallback(opt,FallbackOption{},bad,members)
	if err!=nil {t.Fatal(err)}
	type selectableHealthGroup interface {
		C.ProxyAdapter
		chainHealthGroup
		ForceSet(string)
		SetChainHealthEnabled(bool)
	}
	for _,g:=range []selectableHealthGroup{u,f} {
		t.Run(g.Type().String(),func(t *testing.T){
			// Make URLTest's normal selection deterministic without changing
			// its original delay-selection implementation.
			g.SetChainHealthEnabled(true)
			h:=g.chainState()
			tunnel:=&chainTestTunnel{proxies:map[string]C.Proxy{"Front":adapter.NewProxy(g)}}
			named:=proxydialer.NewByName("Front",tunnel)
			id,_:=proxydialer.NamedDialerIdentity(named,"Front")
			h.publish(h.epoch,chainHealthKey{endpoint:target,owner:id},[]C.Proxy{good},[]C.Proxy{bad},time.Now())
			g.ForceSet("bad")
			if _,err:=named.DialContext(context.Background(),"tcp",target);!errors.Is(err,C.ErrNotSupport){
				t.Fatalf("manual selection overridden: %v",err)
			}
			g.ForceSet("")
			c,err:=named.DialContext(context.Background(),"tcp",target)
			if err!=nil {t.Fatalf("automatic member not switched: %v",err)}
			_ = c.Close()
		})
	}
}

func TestChainHealthSchedulerStopsOnDisable(t *testing.T) {
	lb,err:=NewLoadBalance(GroupCommonOption{Name:"Front",URL:testUrl},LoadBalanceOption{},nil,nil)
	if err!=nil {t.Fatal(err)}
	lb.SetChainHealthEnabled(true)
	ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second)
	defer cancel()
	done:=make(chan error,1)
	go func(){
		// Invalid probe input gives a deterministic report without networking.
		done<-lb.RunChainHealth(ctx,nil,nil,nil,"",204,10*time.Second,func([]ChainProbeResult,error){
			lb.SetChainHealthEnabled(false)
		})
	}()
	select {
	case err:=<-done:
		if !errors.Is(err,context.Canceled){t.Fatalf("scheduler returned %v",err)}
	case <-ctx.Done():t.Fatal("disabled scheduler did not stop")
	}
}

func TestChainHealthLifecycleSlots(t *testing.T) {
	h := chainHealthState{enabled: true, epoch: 1}
	ctx, epoch, stopProbe, err := h.beginProbe(context.Background())
	if err != nil || epoch != 1 {
		t.Fatalf("probe start: epoch %d, error %v", epoch, err)
	}
	defer stopProbe()
	if _, _, _, err := h.beginProbe(context.Background()); err == nil {
		t.Fatal("overlapping probe accepted")
	}
	schedule, stopSchedule, err := h.beginSchedule(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer stopSchedule()
	if _, _, err := h.beginSchedule(context.Background()); err == nil {
		t.Fatal("overlapping scheduler accepted")
	}
	h.mu.Lock()
	h.enabled = false
	h.epoch++
	h.probeCancel()
	h.scheduleCancel()
	h.mu.Unlock()
	if !errors.Is(ctx.Err(), context.Canceled) || !errors.Is(schedule.Err(), context.Canceled) {
		t.Fatal("disable did not cancel active slots")
	}
	h.mu.Lock()
	h.enabled = true
	h.mu.Unlock()
	if _, _, _, err := h.beginProbe(context.Background()); err == nil {
		t.Fatal("cancelled probe still owns slot")
	}
	if _, _, err := h.beginSchedule(context.Background()); err == nil {
		t.Fatal("cancelled scheduler still owns slot")
	}
	// Release each slot before a successor is allowed. Cleanup callbacks are
	// called exactly once by the production callers.
}
