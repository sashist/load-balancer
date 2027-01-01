// Package main runs the reverse proxy server.
package main

import (
	"context"
	"errors"
	"flag"
	"go-load-balancer/internal/balancer"
	"go-load-balancer/internal/health"
	"go-load-balancer/internal/limiter"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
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
	errCh := make(chan error, 1)

	port := flag.String("port", "9000", "proxy server port")
	backends := flag.String("backends", "http://localhost:8081,http://localhost:8082,http://localhost:8083", "proxy backends url (ip:port,)")
	limiterCapacity := flag.Float64("capacity", 5, "capacity of proxy limiter")
	limiterRefillRate := flag.Float64("refill-rate", 5, "refill rate limit")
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

	rateLimiter := limiter.NewLimiter(*limiterCapacity, *limiterRefillRate)
	limiterHandler := rateLimiter.Middleware(lbHandler(sp))

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	srv := &http.Server{
		Addr:              ":" + *port,
		Handler:           limiterHandler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	checker := health.NewChecker(sp, 10*time.Second, 2*time.Second)
	go func() {
		_ = checker.Start(ctx)
	}()
	go func() {
		slog.Info("Reverse Proxy запущен", "port", ":"+*port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	select {
	case err := <-errCh:
		slog.Error("server error", "err", err)
		cancel()
		os.Exit(1) //nolint:gocritic // cancel is already called above
	case <-ctx.Done():
		cancel()
		slog.Info("server shutdown")
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			slog.Error("server shutdown error", "err", err)
		}
		slog.Info("server stopped")

	}

}
