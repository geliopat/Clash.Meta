package outboundgroup

import (
	"context"
	"errors"
	"time"

	C "github.com/metacubex/mihomo/constant"
)

// beginSchedule reserves the scheduler slot for the entire loop, including
// cancellation cleanup. A cancelled scheduler cannot overlap its successor.
func (h *chainHealthState) beginSchedule(parent context.Context) (context.Context, func(), error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.enabled || h.scheduleCancel != nil {
		return nil, nil, errors.New("chain health disabled or scheduler already running")
	}
	ctx, cancel := context.WithCancel(parent)
	h.scheduleCancel = cancel
	return ctx, func() {
		cancel()
		h.mu.Lock()
		defer h.mu.Unlock()
		h.scheduleCancel = nil
	}, nil
}

// RunChainHealth is a caller-owned blocking loop. No goroutine is started
// automatically on config load. The owner/factory and context must belong
// to the same config epoch. Cancellation or disabling the group stops it.
func runChainHealth(group chainHealthGroup, ctx context.Context, owner C.Proxy, liveDialer C.Dialer, factory ChainProbeOwnerFactory, rawURL string, expected uint16, interval time.Duration, report func([]ChainProbeResult,error)) error {
	if interval < chainScheduleMin || interval > chainScheduleMax {
		return errors.New("chain health interval must be 10..60 seconds")
	}
	ctx, stopSchedule, err := group.chainState().beginSchedule(ctx)
	if err != nil {
		return err
	}
	defer stopSchedule()
	for {
		if ctx.Err()!=nil {return ctx.Err()}
		// A round can take up to eight five-second probes. Never overlap rounds.
		round,stop:=context.WithTimeout(ctx,chainRoundTimeout)
		results,err:=probeChain(group,round,owner,liveDialer,factory,rawURL,expected)
		stop()
		if ctx.Err()!=nil{return ctx.Err()}
		if report!=nil {report(results,err)}
		timer:=time.NewTimer(interval)
		select {
		case <-ctx.Done():timer.Stop();return ctx.Err()
		case <-timer.C:
		}
	}
}

func (g *LoadBalance) RunChainHealth(ctx context.Context, owner C.Proxy, liveDialer C.Dialer, factory ChainProbeOwnerFactory, rawURL string, expected uint16, interval time.Duration, report func([]ChainProbeResult,error)) error {
	return runChainHealth(g,ctx,owner,liveDialer,factory,rawURL,expected,interval,report)
}

func (g *URLTest) RunChainHealth(ctx context.Context, owner C.Proxy, liveDialer C.Dialer, factory ChainProbeOwnerFactory, rawURL string, expected uint16, interval time.Duration, report func([]ChainProbeResult,error)) error {
	return runChainHealth(g,ctx,owner,liveDialer,factory,rawURL,expected,interval,report)
}

func (g *Fallback) RunChainHealth(ctx context.Context, owner C.Proxy, liveDialer C.Dialer, factory ChainProbeOwnerFactory, rawURL string, expected uint16, interval time.Duration, report func([]ChainProbeResult,error)) error {
	return runChainHealth(g,ctx,owner,liveDialer,factory,rawURL,expected,interval,report)
}
