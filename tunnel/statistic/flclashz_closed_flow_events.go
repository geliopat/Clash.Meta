package statistic

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// ClosedFlowSubscription is an opt-in bounded nonblocking stream. Only one
// subscription per manager; replacing or disabling it closes the old stream.
// Consumers can resync from history after observing Dropped().
type ClosedFlowSubscription struct {
	mu sync.Mutex
	events chan ClosedFlow
	closed bool
	dropped atomic.Uint64
}

func (s *ClosedFlowSubscription) Events() <-chan ClosedFlow { return s.events }
func (s *ClosedFlowSubscription) Dropped() uint64 { return s.dropped.Load() }

func (s *ClosedFlowSubscription) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.closed = true
		close(s.events)
	}
}

func (s *ClosedFlowSubscription) publish(event ClosedFlow) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed { return }
	select {
	case s.events <- event:
	default: s.dropped.Add(1)
	}
}

// SubscribeClosedFlows replaces the previous stream. Zero disables it.
// Stream closure and dropped counts do not affect active connections.
func (m *Manager) SubscribeClosedFlows(capacity int) (*ClosedFlowSubscription, error) {
	if capacity < 0 || capacity > MaxClosedFlowHistory {
		return nil, fmt.Errorf("closed flow event capacity must be 0..%d", MaxClosedFlowHistory)
	}
	var next *ClosedFlowSubscription
	if capacity > 0 {
		next = &ClosedFlowSubscription{events: make(chan ClosedFlow, capacity)}
	}
	if old := m.closedFlowEvents.Swap(next); old != nil { old.close() }
	return next, nil
}
