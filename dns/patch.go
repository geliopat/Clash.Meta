package dns

import (
	"context"
	"sync"
	"time"

	"github.com/metacubex/mihomo/component/resolver"
	icontext "github.com/metacubex/mihomo/context"

	D "github.com/miekg/dns"
)

type QueryRecord struct {
	Question  D.Question
	Msg       *D.Msg
	Initiator string
	Upstream  string
	Cached    bool
	Stages    []string
	Start     time.Time
	Err       error
}

type QueryNotify func(record QueryRecord)

var DefaultQueryNotify QueryNotify

// Queries from apps reach the resolver through withResolver, which passes the
// DNSContext that Service.ServeMsg created as the context itself.
func queryInitiator(ctx context.Context) string {
	if initiator := resolver.InitiatorFrom(ctx); initiator != "" {
		return initiator
	}
	if _, ok := ctx.(*icontext.DNSContext); ok {
		return resolver.InitiatorApp
	}
	return resolver.InitiatorOther
}

func (r *Resolver) traceCacheHit(ctx context.Context, q D.Question, msg *D.Msg, upstream string) {
	notify := DefaultQueryNotify
	if notify == nil {
		return
	}
	notify(QueryRecord{
		Question:  q,
		Msg:       msg,
		Initiator: queryInitiator(ctx),
		Upstream:  upstream,
		Cached:    true,
		Stages:    []string{"cache-hit"},
		Start:     time.Now(),
	})
}

type exchangeTrace struct {
	notify    QueryNotify
	question  D.Question
	initiator string
	start     time.Time

	mu        sync.Mutex
	upstreams map[*D.Msg]string
	stages []string
}

type exchangeTraceKey struct{}

func (r *Resolver) traceExchange(ctx context.Context, q D.Question, initiator string) (context.Context, *exchangeTrace) {
	notify := DefaultQueryNotify
	if notify == nil {
		return ctx, nil
	}
	trace := &exchangeTrace{
		notify:    notify,
		question:  q,
		initiator: initiator,
		start:     time.Now(),
		upstreams: map[*D.Msg]string{},
	}
	return context.WithValue(ctx, exchangeTraceKey{}, trace), trace
}

func traceAnswer(ctx context.Context, msg *D.Msg, upstream string) {
	trace, _ := ctx.Value(exchangeTraceKey{}).(*exchangeTrace)
	if trace == nil || msg == nil {
		return
	}
	trace.mu.Lock()
	trace.upstreams[msg] = upstream
	trace.mu.Unlock()
}

func (t *exchangeTrace) finish(msg *D.Msg, err error) {
	if t == nil {
		return
	}
	record := QueryRecord{
		Question:  t.question,
		Msg:       msg,
		Initiator: t.initiator,
		Start:     t.start,
		Err:       err,
	}
	if err == nil {
		record.Upstream = t.upstreamFor(msg)
	}
	t.mu.Lock()
	record.Stages = append([]string(nil), t.stages...)
	t.mu.Unlock()
	t.notify(record)
}

func (t *exchangeTrace) upstreamFor(msg *D.Msg) string {
	if t == nil {
		return ""
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.upstreams[msg]
}
