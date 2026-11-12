package main

import (
	"log/slog"
	"net/http"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	slog.Info("Получен запрос", "method", r.Method, "path", r.URL.Path, "addr", r.RemoteAddr)
	_, err := w.Write([]byte("Ответ от бэкенда на порту :8081\n"))
	if err != nil {
		return
	}
}
func main() {
	http.HandleFunc("/", Handler)
	slog.Info("Бэкенд запущен на порту 8081")
	if err := http.ListenAndServe(":8081", nil); err != nil {
		panic(err)
	}
}
