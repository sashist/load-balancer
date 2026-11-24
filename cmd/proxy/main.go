// Package main runs the reverse proxy server.
package main

import (
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"
)

func main() {
	targetURL, err := url.Parse("http://localhost:8081")
	if err != nil {
		slog.Error(err.Error())
		return
	}
	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	slog.Info("Reverse Proxy запущен", "port", ":9000", "target",
		targetURL.String())
	srv := &http.Server{
		Addr:              ":9000",
		Handler:           proxy,
		ReadHeaderTimeout: 5 * time.Second,
	}
	if err = srv.ListenAndServe(); err != nil {
		panic(err)
	}
}
