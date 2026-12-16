package web

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAccessLog(t *testing.T) {
	var logs bytes.Buffer
	h := Application(nil, slog.New(slog.NewJSONHandler(&logs, nil)))
	seen := map[string]bool{}
	for _, tc := range []struct {
		method, path, body, pattern, field, reason string
		status                                     int
	}{
		{"POST", "/cadastro", `{"nome":""}`, "POST /cadastro", "nome", "nome_invalido", 400},
		{"POST", "/cadastro", `{"nome":"privado","email":"privado"}`, "POST /cadastro", "email", "email_invalido", 400},
		{"POST", "/cadastro", `{"nome":"privado","email":"privado@example.org","senha":"privado"}`, "POST /cadastro", "senha", "senha_curta", 400},
		{"POST", "/cadastro", `{"nome":"privado","email":"privado@example.org","senha":"` + strings.Repeat("privado", 40) + `"}`, "POST /cadastro", "senha", "senha_longa", 400},
		{"GET", "/caes/privado/foto", "", "GET /caes/{id}/foto", "", "", 401},
		{"GET", "/privado", "", "", "", "", 404},
		{"GET", "/", "", "GET /{$}", "", "", 200},
	} {
		logs.Reset()
		r := httptest.NewRequest(tc.method, "https://example.org"+tc.path+"?token=privado", strings.NewReader(tc.body))
		r.Header.Set("Origin", "https://example.org")
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Cookie", "teste=privado")
		r.Header.Set("X-Request-ID", "privado")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		id := w.Result().Header.Get("X-Request-ID")
		var event map[string]any
		if id == "" || seen[id] || strings.Contains(logs.String(), "privado") || json.Unmarshal(logs.Bytes(), &event) != nil {
			t.Fatalf("ID ou log inválido para %s", tc.path)
		}
		seen[id] = true
		ms, ok := event["duracao_ms"].(float64)
		if !ok || ms < 0 || w.Code != tc.status || event["status"] != float64(tc.status) || event["request_id"] != id || event["metodo"] != tc.method || event["rota"] != tc.pattern || event["campo"] != optional(tc.field) || event["motivo"] != optional(tc.reason) {
			t.Errorf("evento inesperado: %v", event)
		}
	}
}
func optional(value string) any {
	if value == "" {
		return nil
	}
	return value
}
