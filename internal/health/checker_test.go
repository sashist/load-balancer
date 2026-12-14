package health

import (
	"context"
	"go-load-balancer/internal/balancer"
	"net"
	"testing"
	"time"
)

func TestChecker_CheckAll(t *testing.T) {
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	sp := balancer.NewServerPool()
	backend, err := balancer.NewBackend("http://" + ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	backend.SetAlive(false)
	sp.AddBackend(backend)
	checker := NewChecker(sp, 2*time.Second, 2*time.Second)
	checker.CheckAll(context.Background())
	if !backend.IsAlive() {
		t.Errorf("got %v, want %v", backend.IsAlive(), true)
	}
	_ = ln.Close()
	checker.CheckAll(context.Background())
	if backend.IsAlive() {
		t.Errorf("got %v, want %v", backend.IsAlive(), false)
	}
}
