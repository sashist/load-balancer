package main

import (
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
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
	if err = http.ListenAndServe(":9000", proxy); err != nil {
		panic(err)
	}
}
