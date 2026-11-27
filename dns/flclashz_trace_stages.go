package dns

import "context"

// Only internal fixed labels; never add query names, credentials, or URLs here.
func traceDNSStage(ctx context.Context, stage string) {
	trace, _ := ctx.Value(exchangeTraceKey{}).(*exchangeTrace)
	if trace == nil { return }
	trace.mu.Lock()
	defer trace.mu.Unlock()
	if len(trace.stages) < 32 {
		trace.stages = append(trace.stages, stage)
	}
}
