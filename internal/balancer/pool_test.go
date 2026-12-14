package balancer

import "testing"

func TestServerPool_RoundRobin(t *testing.T) {
	b1, err := NewBackend("http://localhost:8081")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	b2, err := NewBackend("http://localhost:8082")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	b3, err := NewBackend("http://localhost:8083")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	sp := NewServerPool()
	sp.AddBackend(b1)
	sp.AddBackend(b2)
	sp.AddBackend(b3)

	want := []*Backend{b1, b2, b3}
	for _, w := range want {
		got := sp.GetNextBackend()
		if got != w {
			t.Errorf("got %v, want %v", got, w)
		}
	}
}

func TestServerPool_SkipsDeadBackend(t *testing.T) {
	b1, err := NewBackend("http://localhost:8081")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	b2, err := NewBackend("http://localhost:8082")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)

	}
	b3, err := NewBackend("http://localhost:8083")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	sp := NewServerPool()
	sp.AddBackend(b1)
	sp.AddBackend(b2)
	sp.AddBackend(b3)
	b2.SetAlive(false)
	want := []*Backend{b1, b3, b3}
	for _, w := range want {
		got := sp.GetNextBackend()
		if got != w {
			t.Errorf("got %v, want %v", got, w)
		}
	}
}
