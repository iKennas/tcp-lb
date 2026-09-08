package lb

import (
	"sync"
	"sync/atomic"
)

// Backend is an upstream TCP target.
type Backend struct {
	Addr    string
	Healthy atomic.Bool
	Conns   atomic.Int64
}

// Strategy picks the next backend.
type Strategy string

const (
	RoundRobin Strategy = "round-robin"
	LeastConn  Strategy = "least-conn"
)

// Pool manages backends and load-balancing.
type Pool struct {
	mu       sync.Mutex
	backends []*Backend
	rr       int
	strategy Strategy
}

// NewPool creates a pool with the given strategy.
func NewPool(strategy Strategy, addrs ...string) *Pool {
	p := &Pool{strategy: strategy}
	for _, a := range addrs {
		b := &Backend{Addr: a}
		b.Healthy.Store(true)
		p.backends = append(p.backends, b)
	}
	return p
}

// Backends returns a snapshot of backends.
func (p *Pool) Backends() []*Backend {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]*Backend, len(p.backends))
	copy(out, p.backends)
	return out
}

// SetHealthy updates backend health by address.
func (p *Pool) SetHealthy(addr string, healthy bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, b := range p.backends {
		if b.Addr == addr {
			b.Healthy.Store(healthy)
			return
		}
	}
}

// Next selects a healthy backend.
func (p *Pool) Next() *Backend {
	p.mu.Lock()
	defer p.mu.Unlock()
	healthy := make([]*Backend, 0, len(p.backends))
	for _, b := range p.backends {
		if b.Healthy.Load() {
			healthy = append(healthy, b)
		}
	}
	if len(healthy) == 0 {
		return nil
	}
	switch p.strategy {
	case LeastConn:
		best := healthy[0]
		min := best.Conns.Load()
		for _, b := range healthy[1:] {
			if c := b.Conns.Load(); c < min {
				min = c
				best = b
			}
		}
		return best
	default: // round-robin
		start := p.rr % len(healthy)
		p.rr++
		return healthy[start]
	}
}

// IncConn increments active connection count.
func (b *Backend) IncConn() { b.Conns.Add(1) }

// DecConn decrements active connection count.
func (b *Backend) DecConn() { b.Conns.Add(-1) }
