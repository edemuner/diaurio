package web

import (
	"crypto/rand"
	"log/slog"
	"net/http"
	"time"
)

type response struct {
	http.ResponseWriter
	status        int
	field, reason string
}

func (w *response) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *response) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
		w.ResponseWriter.WriteHeader(code)
	}
}

func (w *response) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(p)
}

func accessLog(log *slog.Logger, next http.Handler) http.Handler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		id := rand.Text()
		w.Header().Set("X-Request-ID", id)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		res := &response{ResponseWriter: w}
		next.ServeHTTP(res, r)
		if res.status == 0 {
			res.status = http.StatusOK
		}
		attrs := []slog.Attr{
			slog.String("request_id", id), slog.String("metodo", r.Method),
			slog.String("rota", r.Pattern), slog.Int("status", res.status),
			slog.Int64("duracao_ms", time.Since(start).Milliseconds()),
		}
		if res.field != "" {
			attrs = append(attrs, slog.String("campo", res.field), slog.String("motivo", res.reason))
		}
		log.LogAttrs(r.Context(), slog.LevelInfo, "requisição HTTP", attrs...)
	})
}
