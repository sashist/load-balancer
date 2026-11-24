// Package main runs the backend server.
package main

import (
	"log/slog"
	"net/http"
	"time"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	slog.Info("Получен запрос", "method", r.Method, "path", r.URL.Path, "addr", r.RemoteAddr)
	_, err := w.Write([]byte("Ответ от бэкенда на порту :8081\n"))
	if err != nil {
		return
	}
}
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", Handler)
	slog.Info("Бэкенд запущен на порту 8081")
	srv := &http.Server{
		Addr:              ":8081",
		ReadHeaderTimeout: 5 * time.Second,
		Handler:           mux,
	}
	if err := srv.ListenAndServe(); err != nil {
		panic(err)
	}
}
