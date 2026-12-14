// Package balancer implements load balancing (pool backends)
package balancer

import (
	"fmt"
	"net/http/httputil"
	"net/url"
	"sync/atomic"
)

// Backend represents a single upstream server and its health state
type Backend struct {
	URL          *url.URL
	ReverseProxy *httputil.ReverseProxy
	alive        atomic.Bool
}

// NewBackend creates a Backend for the given raw URL
func NewBackend(rawURL string) (*Backend, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	if parsedURL.Scheme == "" || parsedURL.Host == "" {
		return nil, fmt.Errorf("invalid backend URL %q: scheme and host are required", rawURL)
	}
	reverseProxy := httputil.NewSingleHostReverseProxy(parsedURL)
	backend := &Backend{URL: parsedURL, ReverseProxy: reverseProxy}
	backend.SetAlive(true)
	return backend, nil
}

// SetAlive updates alive status of the Backend
func (b *Backend) SetAlive(alive bool) {
	b.alive.Store(alive)
}

// IsAlive reports whether the Backend is alive
func (b *Backend) IsAlive() bool {
	return b.alive.Load()
}

// ServerPool holds a list of backends and rotates through them using Round-Robin.
type ServerPool struct {
	pool    []*Backend
	current atomic.Uint64
}

// NewServerPool creates an empty ServerPool.
func NewServerPool() *ServerPool {
	return &ServerPool{pool: make([]*Backend, 0)}
}

// AddBackend appends a Backend to the pool.
func (sp *ServerPool) AddBackend(backend *Backend) {
	sp.pool = append(sp.pool, backend)
}

// NextIndex atomically advances the Round-Robin counter and returns the next Backend index.
func (sp *ServerPool) NextIndex() int {
	if len(sp.pool) == 0 {
		return 0
	}
	next := sp.current.Add(1) - 1
	//nolint:gosec // G115: remainder is strictly less than len(sp.pool)
	return int(next % uint64(len(sp.pool)))
}

// GetNextBackend returns the next alive Backend in Round-Robin order, or nil if none are alive.
func (sp *ServerPool) GetNextBackend() *Backend {
	if len(sp.pool) == 0 {
		return nil
	}
	start := sp.NextIndex()
	for i := range sp.pool {
		idx := (start + i) % len(sp.pool)
		if sp.pool[idx].IsAlive() {
			return sp.pool[idx]
		}
	}
	return nil
}
