package web

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestProtecoes(t *testing.T) {
	h := Application(nil, nil)
	for i := 0; i < 15; i++ {
		r := httptest.NewRequest("POST", "https://example.org/cadastro", nil)
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		want := 400
		switch i {
		case 0:
			want = 403
		case 1:
			r.Header.Set("Origin", "https://outro.example.org")
			want = 403
		default:
			r.Header.Set("Origin", "https://example.org")
		}
		if i == 14 {
			want = 429
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("tentativa %d: %d", i, w.Code)
		}
	}
}

func TestCadastroInvalido(t *testing.T) {
	for _, tc := range []struct{ nome, email, senha, aviso string }{
		{"   ", "ana@example.org", "senha-ficticia", "Informe seu nome"},
		{"Ana", "invalido", "senha-ficticia", "Informe um e-mail"},
		{"Ana", "ana@example.org", "curta123", "Use uma senha"},
		{"Ana", "ana@example.org", strings.Repeat("á", 129), "Use uma senha"},
	} {
		form := url.Values{"nome": {tc.nome}, "email": {tc.email}, "senha": {tc.senha}}
		r := httptest.NewRequest("POST", "https://example.org/cadastro", strings.NewReader(form.Encode()))
		r.Header.Set("Origin", "https://example.org")
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		Application(nil, nil).ServeHTTP(w, r)
		body := w.Body.String()
		if w.Code != 400 || !strings.Contains(body, tc.aviso) || strings.Contains(body, tc.senha) ||
			!strings.Contains(body, `value="`+tc.nome+`"`) || !strings.Contains(body, `value="`+tc.email+`"`) {
			t.Errorf("resposta inesperada para %s", tc.aviso)
		}
	}
}
