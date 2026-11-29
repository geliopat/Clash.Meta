package resource

import (
	"context"
	"errors"
	"sync"
)

type scopedFetcherAttempt[V any] struct {
	done chan struct{}
	value V
	same bool
	err error
}

// Coalesce only overlapping remote reads on the same native provider
// instance. A later explicit refresh remains a real conditional check.
type scopedFetcherRefresh[V any] struct {
	mu sync.Mutex
	current *scopedFetcherAttempt[V]
}

func (r *scopedFetcherRefresh[V]) run(ctx context.Context, fetch func() (V, bool, error)) (V, bool, error) {
	var zero V
	if err := ctx.Err(); err != nil {
		return zero, false, err
	}
	r.mu.Lock()
	if attempt := r.current; attempt != nil {
		r.mu.Unlock()
		select {
		case <-ctx.Done():
			return zero, false, ctx.Err()
		case <-attempt.done:
			return attempt.value, attempt.same, attempt.err
		}
	}
	attempt := &scopedFetcherAttempt[V]{done: make(chan struct{})}
	r.current = attempt
	r.mu.Unlock()
	completed := false
	defer func() {
		if !completed {
			attempt.err = errors.New("provider refresh interrupted")
		}
		r.mu.Lock()
		r.current = nil
		close(attempt.done)
		r.mu.Unlock()
	}()
	attempt.value, attempt.same, attempt.err = fetch()
	completed = true
	return attempt.value, attempt.same, attempt.err
}
