package proxydialer

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"sync/atomic"

	C "github.com/metacubex/mihomo/constant"
)

type Tunnel interface {
	C.Tunnel
	Proxies() map[string]C.Proxy
}

var namedDialerSequence atomic.Uint64

type namedDialerIdentityKey struct{}

type byNameProxyDialer struct {
	identity uint64
	proxyName string
	tunnel    C.Tunnel
}

func (d byNameProxyDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	ctx, err := enterDial(ctx, d.proxyName, address)
	if err != nil {
		return nil, err
	}
	ctx = context.WithValue(ctx, namedDialerIdentityKey{}, d.identity)
	tunnel, _ := d.tunnel.(Tunnel)
	if tunnel == nil {
		return nil, fmt.Errorf("tunnel is invalid, must be proxydialer.Tunnel, but got: %T", d.tunnel)
	}
	proxies := tunnel.Proxies()
	proxy, ok := proxies[d.proxyName]
	if !ok {
		return nil, fmt.Errorf("proxyName[%s] not found", d.proxyName)
	}
	observe := beginChainObservation(d.proxyName, address, network)
	conn, err := New(proxy, true).DialContext(ctx, network, address)
	if observe != nil { observe(conn, err) }
	return conn, err
}

func (d byNameProxyDialer) ListenPacket(ctx context.Context, network, address string, rAddrPort netip.AddrPort) (net.PacketConn, error) {
	ctx, err := enterDial(ctx, d.proxyName, rAddrPort.String())
	if err != nil {
		return nil, err
	}
	ctx = context.WithValue(ctx, namedDialerIdentityKey{}, d.identity)
	tunnel, _ := d.tunnel.(Tunnel)
	if tunnel == nil {
		return nil, fmt.Errorf("tunnel is invalid, must be proxydialer.Tunnel, but got: %T", d.tunnel)
	}
	proxies := tunnel.Proxies()
	proxy, ok := proxies[d.proxyName]
	if !ok {
		return nil, fmt.Errorf("proxyName[%s] not found", d.proxyName)
	}
	observe := beginChainObservation(d.proxyName, rAddrPort.String(), network)
	conn, err := New(proxy, true).ListenPacket(ctx, network, address, rAddrPort)
	if observe != nil { observe(conn, err) }
	return conn, err
}

func NewByName(proxyName string, tunnel C.Tunnel) C.Dialer {
	return byNameProxyDialer{identity: namedDialerSequence.Add(1), proxyName: proxyName, tunnel: tunnel}
}

// NamedDialerIdentity binds chain-health evidence to one original dialer
// instance. No credentials or proxy names are used as identity.
func NamedDialerIdentity(d C.Dialer, group string) (uint64,bool) {
	named,ok:=d.(byNameProxyDialer)
	if !ok || named.proxyName!=group || named.identity==0 {return 0,false}
	return named.identity,true
}

func NamedChainDialIdentity(ctx context.Context,group string)(uint64,bool) {
	if _,ok:=NamedChainDialTarget(ctx,group);!ok{return 0,false}
	id,ok:=ctx.Value(namedDialerIdentityKey{}).(uint64)
	return id,ok && id!=0
}
