package store

import (
	"context"
	"github.com/Langa2007/forex-signal-platform/internal/analysis"
	"sync"
)

type Repository interface {
	SaveSignal(context.Context, analysis.Signal) error
	LatestSignals(context.Context, int) ([]analysis.Signal, error)
}
type Memory struct {
	mu      sync.RWMutex
	signals []analysis.Signal
}

func NewMemory() *Memory { return &Memory{signals: []analysis.Signal{}} }
func (m *Memory) SaveSignal(_ context.Context, s analysis.Signal) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.signals = append(m.signals, s)
	if len(m.signals) > 1000 {
		m.signals = m.signals[len(m.signals)-1000:]
	}
	return nil
}
func (m *Memory) LatestSignals(_ context.Context, n int) ([]analysis.Signal, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if n < 1 || n > 100 {
		n = 20
	}
	start := len(m.signals) - n
	if start < 0 {
		start = 0
	}
	out := append([]analysis.Signal(nil), m.signals[start:]...)
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}
