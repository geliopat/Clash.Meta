package statistic

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

// ClosedFlow is a lightweight snapshot at removal from the active tracker map.
// It deliberately excludes destination, IP, process, user and rule payload.
// Configured chain names may contain user-provided labels.
// Counters represent the removal instant, not any subsequent in-flight I/O.
type ClosedFlow struct {
	ID        string    `json:"id"`
	Start     time.Time `json:"start"`
	RemovedAt time.Time `json:"removedAt"`
	Upload    int64     `json:"upload"`
	Download  int64     `json:"download"`
	Chains    []string  `json:"chains"`
	Rule      string    `json:"rule"`
}

const (
	MaxClosedFlowHistory    = 1024
	maxClosedFlowHops       = 16
	maxClosedFlowLabelBytes = 128
)

type closedFlowHistory struct {
	current atomic.Pointer[closedFlowBuffer]
}

type closedFlowBuffer struct {
	mu          sync.Mutex
	ring        []ClosedFlow
	next, count int
}

// SetClosedFlowHistoryCapacity explicitly opts in; zero disables and clears.
// Reconfiguration clears retained records. No persistence or network API.
func (m *Manager) SetClosedFlowHistoryCapacity(capacity int) error {
	if capacity < 0 || capacity > MaxClosedFlowHistory {
		return fmt.Errorf("closed flow history capacity must be 0..%d", MaxClosedFlowHistory)
	}
	var buffer *closedFlowBuffer
	if capacity > 0 {
		buffer = &closedFlowBuffer{ring: make([]ClosedFlow, capacity)}
	}
	// In-flight removals retain only their old buffer; they cannot leak
	// records into a newly enabled history after clearing or reconfiguring.
	m.closedFlows.current.Store(buffer)
	return nil
}

// ClosedFlowHistory returns independent snapshots, newest first.
func (m *Manager) ClosedFlowHistory() []ClosedFlow {
	h := m.closedFlows.current.Load()
	if h == nil {
		return []ClosedFlow{}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]ClosedFlow, 0, h.count)
	for i := 0; i < h.count; i++ {
		item := h.ring[(h.next + len(h.ring) - 1 - i) % len(h.ring)]
		item.Chains = append([]string(nil), item.Chains...)
		out = append(out, item)
	}
	return out
}

func boundedFlowLabel(s string) string {
	if len(s) > maxClosedFlowLabelBytes {
		n := maxClosedFlowLabelBytes
		for n > 0 && !utf8.RuneStart(s[n]) {
			n--
		}
		s = s[:n]
	}
	return strings.Clone(s)
}

func snapshotClosedFlow(info *TrackerInfo) ClosedFlow {
	n := len(info.Chain)
	if n > maxClosedFlowHops {
		n = maxClosedFlowHops
	}
	chains := make([]string, n)
	for i := range chains {
		chains[i] = boundedFlowLabel(info.Chain[i])
	}
	return ClosedFlow{
		ID: info.UUID.String(),
		Start: info.Start,
		RemovedAt: time.Now(),
		Upload: info.UploadTotal.Load(),
		Download: info.DownloadTotal.Load(),
		Chains: chains,
		Rule: boundedFlowLabel(info.Rule),
	}
}

func (h *closedFlowBuffer) record(event ClosedFlow) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.ring) == 0 { return }
	h.ring[h.next] = event
	h.next = (h.next + 1) % len(h.ring)
	if h.count < len(h.ring) {
		h.count++
	}
}
