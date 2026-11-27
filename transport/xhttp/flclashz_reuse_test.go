package xhttp

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestExpiredBusyTransportDrainsWithoutNewSessions(t *testing.T) {
	var created atomic.Int64
	manager, err := NewReuseManager(&ReuseConfig{
		MaxConcurrency: "8",
		MaxConnections: "1",
		HMaxRequestTimes: "100",
		HMaxReusableSecs: "60",
	}, makeTestTransportFactory(&created))
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	first := manager.GetTransport().(*ReuseTransport)
	// No sleeps: force expiration while the only lease remains active.
	manager.mu.Lock()
	first.entry.unreusableAt = time.Now().Add(-time.Second)
	manager.mu.Unlock()
	second := manager.GetTransport().(*ReuseTransport)
	if first.entry == second.entry {
		t.Fatal("expired busy transport accepted a new session")
	}
	if first.entry.isClosed() {
		t.Fatal("active session was interrupted on expiration")
	}
	_ = first.Close()
	if !first.entry.isClosed() {
		t.Fatal("expired transport did not close after last lease")
	}
	_ = second.Close()
}
