package outboundgroup

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"net/netip"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/metacubex/http"
	"github.com/metacubex/mihomo/component/ca"
	"github.com/metacubex/mihomo/component/proxydialer"
	C "github.com/metacubex/mihomo/constant"
)

const (
	chainProbeLimit = 8
	chainProbeTimeout = 5 * time.Second
	chainRoundTimeout = 45 * time.Second
	chainEvidenceTTL = time.Minute
	chainEvidenceLimit = 64
	chainScheduleMin = 10 * time.Second
	chainScheduleMax = time.Minute
)

// Chain health is deliberately scoped to one load-balance group instance,
// TCP server endpoint, and actual member object. No global health changes.
type chainHealthState struct {
	mu sync.Mutex
	enabled bool
	epoch uint64
	probing bool
	probeCancel context.CancelFunc
	scheduleCancel context.CancelFunc
	targets map[chainHealthKey]chainVerdict
}

type chainHealthKey struct { endpoint string; owner uint64 }

type chainVerdict struct {
	expires time.Time
	good, bad []C.Proxy
}

type ChainProbeResult struct {
	Member string
	Verified bool // requested member was actually used by the owner's dial
	Healthy bool // verified HTTPS response with the expected status
	Delay time.Duration
	Error string
}

// ChainProbeOwnerFactory constructs a disposable owner from the identical
// proxy config. Its DialerForAPI must be bind(original named dialer).
// The binder carries the proof through transports with their own contexts.
type ChainProbeOwnerFactory func(bind func(C.Dialer) C.Dialer) (C.Proxy, error)

type scopedChainProbeDialer struct {
	base C.Dialer
	pin *chainProbePin
	lifetime context.Context
}

func (d scopedChainProbeDialer) DialContext(ctx context.Context, network, address string) (net.Conn,error) {
	if d.base == nil || (network!="tcp" && network!="tcp4" && network!="tcp6") ||
		chainEndpoint(address)!=d.pin.target {
		d.pin.ambiguous.Store(true)
		return nil,errors.New("unsupported chain probe transport or endpoint")
	}
	if err:=d.lifetime.Err();err!=nil { return nil,err }
	ctx,cancel:=context.WithCancel(context.WithValue(ctx,chainProbeKey{},d.pin))
	stop:=context.AfterFunc(d.lifetime,cancel)
	conn,err:=d.base.DialContext(ctx,network,address)
	if err!=nil { stop(); cancel() }
	// A successful stream can still depend on its dial context. Its
	// lifetime remains bounded by the enclosing probe, not this call.
	return conn,err
}

func (d scopedChainProbeDialer) ListenPacket(context.Context,string,string,netip.AddrPort)(net.PacketConn,error) {
	d.pin.ambiguous.Store(true)
	return nil,errors.New("UDP chain probe is not supported")
}

type chainProbeKey struct{}
type chainProbePin struct {
	group chainHealthGroup
	target string
	member C.Proxy
	used atomic.Bool
	ambiguous atomic.Bool
}

func sameChainMember(a,b C.Proxy) bool {
	return a != nil && b != nil && reflect.TypeOf(a)==reflect.TypeOf(b) &&
		reflect.TypeOf(a).Comparable() && a==b
}

func chainContains(members []C.Proxy, p C.Proxy) bool {
	for _, member := range members { if sameChainMember(member,p) { return true } }
	return false
}

func chainEligible(p C.Proxy) bool {
	// Only concrete proxy transports; never DIRECT, reject, PASS or a nested
	// group whose eventual leaf is unknown.
	return p!=nil && p.Type()>=C.Shadowsocks && p.Type()<=C.GostRelay
}

func chainEndpoint(raw string) string {
	host,port,err:=net.SplitHostPort(raw)
	if err!=nil || host=="" || port=="" || len(raw)>512 { return "" }
	return net.JoinHostPort(strings.ToLower(strings.TrimSuffix(host,".")),port)
}

// SetChainHealthEnabled is opt-in and resets all evidence. No subscriptions
// or existing strategy defaults are changed.
type chainHealthGroup interface {
	Name() string
	GetProxies(bool) []C.Proxy
	chainState() *chainHealthState
	chainTestURL() string
	chainAutomatic() bool
}

func setChainHealthEnabled(group chainHealthGroup, enabled bool) {
	h:=group.chainState()
	h.mu.Lock()
	defer h.mu.Unlock()
	h.epoch++
	if h.probeCancel != nil { h.probeCancel() }
	if h.scheduleCancel != nil { h.scheduleCancel() }
	h.enabled=enabled
	h.targets=nil
}

func chainProbeMember(lb chainHealthGroup, ctx context.Context,m *C.Metadata) (C.Proxy,bool) {
	pin,_:=ctx.Value(chainProbeKey{}).(*chainProbePin)
	if pin==nil || pin.group!=lb || m==nil || m.Type!=C.INNER ||
		m.NetWork!=C.TCP || chainEndpoint(m.RemoteAddress())!=pin.target {
		return nil,false
	}
	// Only a currently configured concrete member can be pinned. A second
	// matching dial is not replayed; lack of a clean proof is inconclusive.
	if target, ok := proxydialer.NamedChainDialTarget(ctx, lb.Name()); !ok || chainEndpoint(target) != pin.target {
		return nil, false
	}
	if !chainEligible(pin.member) || !chainContains(lb.GetProxies(false),pin.member) || !pin.used.CompareAndSwap(false,true) {
		pin.ambiguous.Store(true)
		return nil,true
	}
	return pin.member,true
}

func (h *chainHealthState) choose(target chainHealthKey, normal C.Proxy, members []C.Proxy, now time.Time, alive func(C.Proxy)bool) C.Proxy {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.enabled { return normal }
	v,ok:=h.targets[target]
	if !ok { return normal }
	if !now.Before(v.expires) { delete(h.targets,target); return normal }
	if !chainContains(v.bad,normal) || !chainContains(members,normal) { return normal }
	for _,p:=range members {
		if chainEligible(p) && chainContains(v.good,p) && alive(p) { return p }
	}
	// No new route when the evidence is stale or no known-good member remains.
	return normal
}

func (h *chainHealthState) publish(epoch uint64,target chainHealthKey,good,bad []C.Proxy,now time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.enabled || h.epoch!=epoch { return }
	if len(good)==0 || len(bad)==0 {
		delete(h.targets,target)
		return
	}
	if h.targets==nil { h.targets=make(map[chainHealthKey]chainVerdict) }
	for k,v:=range h.targets { if !now.Before(v.expires) { delete(h.targets,k) } }
	if len(h.targets)>=chainEvidenceLimit {
		var oldest chainHealthKey
		var at time.Time
		for k,v:=range h.targets { if at.IsZero() || v.expires.Before(at) { oldest,at=k,v.expires } }
		delete(h.targets,oldest)
	}
	h.targets[target]=chainVerdict{expires:now.Add(chainEvidenceTTL),good:good,bad:bad}
}

// beginProbe owns the active probe slot until the caller returns. Disabling
// the group cancels the context but does not permit overlapping probes.
func (h *chainHealthState) beginProbe(parent context.Context) (context.Context, uint64, func(), error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.enabled || h.probing {
		return nil, 0, nil, errors.New("chain health disabled or probe already running")
	}
	ctx, cancel := context.WithCancel(parent)
	h.probing = true
	h.probeCancel = cancel
	return ctx, h.epoch, func() {
		cancel()
		h.mu.Lock()
		defer h.mu.Unlock()
		h.probing = false
		h.probeCancel = nil
	}, nil
}

// ProbeChain performs explicitly requested synthetic HTTPS HEAD probes
// through owner (the downstream proxy) with a scoped pin on this group's
// front hop. It does not call URLTest or change selector state. Pooled
// transports that never consult the pin yield inconclusive results.
func probeChain(lb chainHealthGroup, ctx context.Context, owner C.Proxy, liveDialer C.Dialer, newProbeOwner ChainProbeOwnerFactory, rawURL string, expected uint16) ([]ChainProbeResult,error) {
	u,err:=url.Parse(rawURL)
	if err!=nil || u.Scheme!="https" || u.Hostname()=="" || u.User!=nil || u.Fragment!="" || expected<200 || expected>599 {
		return nil,errors.New("chain probe requires HTTPS URL and explicit HTTP status")
	}
	if newProbeOwner == nil || !chainEligible(owner) || owner.ProxyInfo().DialerProxy!=lb.Name() {
		return nil,errors.New("owner must be a concrete proxy using this dialer-proxy group")
	}
	target:=chainEndpoint(owner.Addr())
	if target=="" { return nil,errors.New("owner server endpoint is invalid") }
	ownerID,ok:=proxydialer.NamedDialerIdentity(liveDialer,lb.Name())
	if !ok { return nil,errors.New("live owner must supply its original named dialer") }
	key:=chainHealthKey{endpoint:target,owner:ownerID}
	h := lb.chainState()
	ctx, epoch, stopProbe, err := h.beginProbe(ctx)
	if err != nil {
		return nil, err
	}
	defer stopProbe()
	var results []ChainProbeResult
	var good,bad []C.Proxy
	var owned []C.Proxy
	for _,member:=range lb.GetProxies(false) {
		if len(results)>=chainProbeLimit || ctx.Err()!=nil { break }
		if !chainEligible(member) || sameChainMember(member,owner) || !member.AliveForTestUrl(lb.chainTestURL()) { continue }
		// A separate owner instance per member avoids seeding the live owner's
		// XHTTP/mux pool with a transport pinned for diagnostics. The caller
		// must create a fresh, independently owned adapter from the same config.
		pin:=&chainProbePin{group:lb,target:target,member:member}
		probeCtx,cancel:=context.WithTimeout(context.WithValue(ctx,chainProbeKey{},pin),chainProbeTimeout)
		probeOwner, err := newProbeOwner(func(base C.Dialer) C.Dialer {
			return scopedChainProbeDialer{base:base,pin:pin,lifetime:probeCtx}
		})
		if err != nil { cancel(); return results, err }
		if probeOwner == nil || sameChainMember(probeOwner,owner) || chainContains(owned,probeOwner) || chainContains(lb.GetProxies(false),probeOwner) {
			cancel()
			return results,errors.New("probe factory must return a new isolated owner")
		}
		owned = append(owned,probeOwner)
		if probeOwner.Type()!=owner.Type() || chainEndpoint(probeOwner.Addr())!=target || probeOwner.ProxyInfo().DialerProxy!=lb.Name() {
			cancel()
			_ = probeOwner.Close()
			return results,errors.New("isolated probe owner does not match live owner")
		}
		start:=time.Now()
		probeErr:=probeChainHTTPS(probeCtx,probeOwner,u,expected)
		cancel()
		_ = probeOwner.Close()
		result:=ChainProbeResult{Member:member.Name(),Verified:pin.used.Load() && !pin.ambiguous.Load(),Delay:time.Since(start)}
		if probeErr!=nil { result.Error=probeErr.Error() }
		result.Healthy=result.Verified && probeErr==nil
		results=append(results,result)
		if ctx.Err()!=nil { break }
		if result.Healthy { good=append(good,member) } else if result.Verified { bad=append(bad,member) }
	}
	if ctx.Err()!=nil { return results,ctx.Err() }
	// Only comparative evidence with at least one successful alternative
	// can influence new dials. All-fail does not blame front members.
	h.publish(epoch,key,good,bad,time.Now())
	return results,nil
}

func probeChainHTTPS(ctx context.Context,owner C.Proxy,u *url.URL,expected uint16) error {
	tlsConfig,err:=ca.GetTLSConfig(ca.Option{})
	if err!=nil { return err }
	transport:=&http.Transport{
		DialContext:func(ctx context.Context,network,address string)(net.Conn,error){
			m:=&C.Metadata{NetWork:C.TCP,Type:C.INNER}
			if err:=m.SetRemoteAddress(address);err!=nil{return nil,err}
			return owner.DialContext(ctx,m)
		},
		TLSClientConfig:tlsConfig,
		TLSHandshakeTimeout:chainProbeTimeout,
		DisableKeepAlives:true,
	}
	defer transport.CloseIdleConnections()
	client:=&http.Client{Transport:transport,Timeout:chainProbeTimeout,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
	req,err:=http.NewRequestWithContext(ctx,http.MethodHead,u.String(),nil)
	if err!=nil{return err}
	resp,err:=client.Do(req)
	if err!=nil{return err}
	defer resp.Body.Close()
	if uint16(resp.StatusCode)!=expected{return fmt.Errorf("chain probe HTTP status %d",resp.StatusCode)}
	return nil
}

// chooseChainMember changes only a fresh named TCP dial in an automatic group.
func chooseChainMember(group chainHealthGroup, ctx context.Context, metadata *C.Metadata, normal C.Proxy) C.Proxy {
	if metadata == nil || metadata.NetWork != C.TCP || metadata.Type != C.INNER || !group.chainAutomatic() {
		return normal
	}
	target, ok := proxydialer.NamedChainDialTarget(ctx, group.Name())
	if !ok { return normal }
	endpoint := chainEndpoint(target)
	if endpoint == "" || endpoint != chainEndpoint(metadata.RemoteAddress()) { return normal }
	ownerID,ok:=proxydialer.NamedChainDialIdentity(ctx,group.Name())
	if !ok { return normal }
	return group.chainState().choose(chainHealthKey{endpoint:endpoint,owner:ownerID}, normal, group.GetProxies(false), time.Now(),
		func(p C.Proxy) bool { return p.AliveForTestUrl(group.chainTestURL()) })
}
