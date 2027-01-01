// Package main runs the reverse proxy server.
package main

import (
	"context"
	"flag"
	"go-load-balancer/internal/balancer"
	"go-load-balancer/internal/health"
	"go-load-balancer/internal/limiter"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"
)

func lbHandler(pool *balancer.ServerPool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		nextBackend := pool.GetNextBackend()
		if nextBackend == nil {
			http.Error(w, "service not available", http.StatusServiceUnavailable)
			return
		}
		nextBackend.ReverseProxy.ServeHTTP(w, r)
	}
}
func main() {
	port := flag.String("port", "9000", "proxy server port")
	backends := flag.String("backends", "http://localhost:8081,http://localhost:8082,http://localhost:8083", "proxy backends url (ip:port,)")
	limiterCapacity := flag.Float64("capacity", 5, "capacity of proxy limiter")
	limiterRefillRate := flag.Float64("refill-rate", 5, "refil rate limit")
	flag.Parse()

	sp := balancer.NewServerPool()
	for _, raw := range strings.Split(*backends, ",") {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		b, err := balancer.NewBackend(raw)
		if err != nil {
			slog.Error("invalid backend", "url", raw, "err", err)
			os.Exit(1)
		}
		sp.AddBackend(b)
	}
	if len(sp.Backends()) == 0 {
		slog.Error("no backends configured")
		os.Exit(1)
	}

	slog.Info("Reverse Proxy запущен", "port", ":"+*port)
	rateLimiter := limiter.NewLimiter(*limiterCapacity, *limiterRefillRate)
	limiterHandler := rateLimiter.Middleware(lbHandler(sp))
	srv := &http.Server{
		Addr:              ":" + *port,
		Handler:           limiterHandler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	ctx, cancel := context.WithCancel(context.Background())
	checker := health.NewChecker(sp, 10*time.Second, 2*time.Second)
	go func() {
		_ = checker.Start(ctx)
	}()
	if err := srv.ListenAndServe(); err != nil {
		cancel()
		slog.Error("server error", "err", err)
		os.Exit(1)
	}
	cancel()
}
