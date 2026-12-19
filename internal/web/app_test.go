package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func post(h http.Handler, origin, format, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "https://example.org/cadastro", strings.NewReader(body))
	r.Header.Set("Origin", origin)
	r.Header.Set("Content-Type", format)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func checkProblem(t *testing.T, w *httptest.ResponseRecorder, status int, code, field string) problem {
	t.Helper()
	var p problem
	if w.Code != status || w.Header().Get("Content-Type") != "application/json" ||
		w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("X-Request-ID") == "" ||
		json.Unmarshal(w.Body.Bytes(), &p) != nil || p.Code != code || p.Field != field || p.Message == "" {
		t.Fatalf("resposta inesperada: %d %s", w.Code, w.Body)
	}
	return p
}

func TestProtecoes(t *testing.T) {
	h := Application(nil, nil)
	for _, origin := range []string{"", "https://outro.example.org"} {
		checkProblem(t, post(h, origin, "application/json", "{}"), 403, "origem_invalida", "")
	}
	const origin = "https://example.org"
	checkProblem(t, post(h, origin, "application/x-www-form-urlencoded", "nome=x"), 415, "formato_invalido", "")
	for _, body := range []string{"", "null", "[]", "{}{}", `{"nome":null}`, `{"senha":123}`, "{", "{\"nome\":\"\xff\"}", strings.Repeat(" ", 8192) + "{}"} {
		checkProblem(t, post(h, origin, "application/json", body), 400, "dados_invalidos", "")
	}
	for range 12 {
		checkProblem(t, post(h, origin, "application/json", "{}"), 400, "nome_invalido", "nome")
	}
	checkProblem(t, post(h, origin, "application/json", "{}"), 429, "limite_atingido", "")
}

func TestCadastroInvalido(t *testing.T) {
	for _, tc := range []struct{ nome, email, senha, campo, codigo, aviso string }{
		{"   ", "ana@example.org", "senha-ficticia", "nome", "nome_invalido", "Informe seu nome"},
		{"Ana", "email-sem-arroba", "senha-ficticia", "email", "email_invalido", "Informe um e-mail"},
		{"Ana", "ana@example.org", strings.Repeat("á", 7), "senha", "senha_curta", "Use uma senha de pelo menos 8 caracteres."},
		{"Ana", "ana@example.org", strings.Repeat("🐶", 51), "senha", "senha_longa", "Use uma senha de até 50 caracteres."},
	} {
		body, _ := json.Marshal(map[string]string{"nome": tc.nome, "email": tc.email, "senha": tc.senha})
		w := post(Application(nil, nil), "https://example.org", "application/json; charset=utf-8", string(body))
		p := checkProblem(t, w, 400, tc.codigo, tc.campo)
		if len(w.Result().Cookies()) != 0 {
			t.Fatal("cadastro inválido devolveu cookie")
		}
		if !strings.Contains(p.Message, tc.aviso) || strings.Contains(w.Body.String(), tc.senha) || strings.Contains(w.Body.String(), tc.email) {
			t.Errorf("resposta inesperada para %s", tc.aviso)
		}
	}
}
