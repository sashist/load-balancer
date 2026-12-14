// Package main runs the reverse proxy server.
package main

import (
	"flag"
	"go-load-balancer/internal/balancer"
	"log/slog"
	"net/http"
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
	flag.Parse()

	sp := balancer.NewServerPool()
	for _, raw := range strings.Split(*backends, ",") {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		b, err := balancer.NewBackend(raw)
		if err != nil {
			slog.Error(err.Error())
			return
		}
		sp.AddBackend(b)
	}
	slog.Info("Reverse Proxy запущен", "port", ":"+*port)
	srv := &http.Server{
		Addr:              ":" + *port,
		Handler:           lbHandler(sp),
		ReadHeaderTimeout: 5 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		panic(err)
	}
}
