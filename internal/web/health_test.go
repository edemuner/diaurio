package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
		err    error
	}{
		{200, `{"status":"ok"}`, nil},
		{503, `{"status":"unavailable"}`, errors.New("segredo")},
	} {
		var logs bytes.Buffer
		h := Handler(func(ctx context.Context) error {
			if _, ok := ctx.Deadline(); !ok {
				t.Error("consulta sem prazo")
			}
			return tc.err
		}, slog.New(slog.NewJSONHandler(&logs, nil)))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/healthz?token=segredo", nil))
		if w.Code != tc.status || w.Body.String() != tc.body || w.Header().Get("Content-Type") != "application/json" || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("resposta inesperada: %v", w)
		}
		if !json.Valid(logs.Bytes()) || strings.Contains(logs.String(), "segredo") {
			t.Error("log inválido ou com dados sensíveis")
		}
	}
}

func TestMethod(t *testing.T) {
	w := httptest.NewRecorder()
	Handler(nil, nil).ServeHTTP(w, httptest.NewRequest("POST", "/healthz", nil))
	if w.Code != 405 {
		t.Errorf("status %d", w.Code)
	}
}
