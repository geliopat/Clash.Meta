package outboundgroup

import (
 "context"
 C "github.com/metacubex/mihomo/constant"
)

func (lb *LoadBalance) chainState() *chainHealthState { return &lb.chainHealth }
func (lb *LoadBalance) chainTestURL() string { return lb.testUrl }
func (lb *LoadBalance) chainAutomatic() bool { return true }
func (lb *LoadBalance) SetChainHealthEnabled(enabled bool) { setChainHealthEnabled(lb, enabled) }
func (lb *LoadBalance) ProbeChain(ctx context.Context, owner C.Proxy, liveDialer C.Dialer, factory ChainProbeOwnerFactory, rawURL string, expected uint16) ([]ChainProbeResult,error) {
	return probeChain(lb,ctx,owner,liveDialer,factory,rawURL,expected)
}

func (u *URLTest) chainState() *chainHealthState { return &u.chainHealth }
func (u *URLTest) chainTestURL() string { return u.testUrl }
func (u *URLTest) chainFixed() string {
	u.selectionMu.Lock()
	defer u.selectionMu.Unlock()
	return u.selected
}
func (u *URLTest) chainAutomatic() bool { return u.chainFixed() == "" }
func (u *URLTest) SetChainHealthEnabled(enabled bool) { setChainHealthEnabled(u, enabled) }
func (u *URLTest) ProbeChain(ctx context.Context, owner C.Proxy, liveDialer C.Dialer, factory ChainProbeOwnerFactory, rawURL string, expected uint16) ([]ChainProbeResult,error) {
	return probeChain(u,ctx,owner,liveDialer,factory,rawURL,expected)
}

func (f *Fallback) chainState() *chainHealthState { return &f.chainHealth }
func (f *Fallback) chainTestURL() string { return f.testUrl }
func (f *Fallback) chainFixed() string {
	f.selectionMu.Lock()
	defer f.selectionMu.Unlock()
	return f.selected
}
func (f *Fallback) chainAutomatic() bool { return f.chainFixed() == "" }
func (f *Fallback) SetChainHealthEnabled(enabled bool) { setChainHealthEnabled(f, enabled) }
func (f *Fallback) ProbeChain(ctx context.Context, owner C.Proxy, liveDialer C.Dialer, factory ChainProbeOwnerFactory, rawURL string, expected uint16) ([]ChainProbeResult,error) {
	return probeChain(f,ctx,owner,liveDialer,factory,rawURL,expected)
}
