package web

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

func Handler(ping func(context.Context) error, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		code, body := http.StatusOK, `{"status":"ok"}`
		if ping(ctx) != nil {
			code, body = http.StatusServiceUnavailable, `{"status":"unavailable"}`
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(code)
		_, _ = w.Write([]byte(body))
		log.Info("saúde", "status", code, "duracao_ms", time.Since(start).Milliseconds())
	})
	return mux
}
