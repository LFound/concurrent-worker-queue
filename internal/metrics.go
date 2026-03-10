package internal

import "sync"

type Metrics struct {
	mu        sync.Mutex
	Accepted  int
	Rejected  int
	Processed int
}

func (m *Metrics) IncAccepted() {
	m.mu.Lock()
	m.Accepted++
	m.mu.Unlock()
}

func (m *Metrics) IncRejected() {
	m.mu.Lock()
	m.Rejected++
	m.mu.Unlock()
}

func (m *Metrics) IncProcessed() {
	m.mu.Lock()
	m.Processed++
	m.mu.Unlock()
}

func (m *Metrics) Snapshot() (accepted, rejected, processed int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.Accepted, m.Rejected, m.Processed
}