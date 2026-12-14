// Package health implements active health checking for backend servers.
package health

import (
	"context"
	"go-load-balancer/internal/balancer"
	"net"
	"net/url"
	"time"
)

// Checker periodically probes backends in a ServerPool and updates their alive state.
type Checker struct {
	pool     *balancer.ServerPool
	interval time.Duration
	timeout  time.Duration
}

// NewChecker creates a Checker with the given pool, check interval, and dial timeout.
func NewChecker(pool *balancer.ServerPool, interval, timeout time.Duration) *Checker {
	return &Checker{pool: pool, interval: interval, timeout: timeout}
}

// IsAlive reports whether the target backend accepts TCP connections within the configured timeout.
func (c *Checker) IsAlive(ctx context.Context, target *url.URL) bool {
	d := net.Dialer{Timeout: c.timeout}
	conn, err := d.DialContext(ctx, "tcp", target.Host)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// CheckAll probes every backend in the pool and updates its alive state.
func (c *Checker) CheckAll(ctx context.Context) {
	for _, backend := range c.pool.Backends() {
		alive := c.IsAlive(ctx, backend.URL)
		backend.SetAlive(alive)
	}
}

// Start runs periodic health checks until ctx is cancelled.
func (c *Checker) Start(ctx context.Context) error {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			c.CheckAll(ctx)
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
