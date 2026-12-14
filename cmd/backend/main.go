// Package main runs the backend server.
package main

import (
	"flag"
	"log/slog"
	"net/http"
	"time"
)

func makeHandler(port string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("Получен запрос", "method", r.Method, "path", r.URL.Path, "addr", r.RemoteAddr)
		_, err := w.Write([]byte("Ответ от бэкенда на порту :" + port + "\n"))
		if err != nil {
			return
		}
	}
}

func main() {
	mux := http.NewServeMux()
	port := flag.String("port", "8081", "port listen on")
	flag.Parse()

	mux.HandleFunc("/", makeHandler(*port))

	slog.Info("Бэкенд запущен на порту ", "port", *port)

	srv := &http.Server{
		Addr:              ":" + *port,
		ReadHeaderTimeout: 5 * time.Second,
		Handler:           mux,
	}
	if err := srv.ListenAndServe(); err != nil {
		panic(err)
	}
}
