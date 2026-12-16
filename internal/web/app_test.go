package web

import (
	"net/http/httptest"
	"net/url"
	"regexp"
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
	for _, tc := range []struct{ nome, email, senha, campo, aviso string }{
		{"   ", "ana@example.org", "senha-ficticia", "nome", "Informe seu nome"},
		{"Ana", "invalido", "senha-ficticia", "email", "Informe um e-mail"},
		{"Ana", "ana@example.org", strings.Repeat("á", 11), "senha", "Use uma senha de pelo menos 12 caracteres."},
		{"Ana", "ana@example.org", strings.Repeat("🐶", 257), "senha", "Use uma senha de até 256 caracteres."},
	} {
		form := url.Values{"nome": {tc.nome}, "email": {tc.email}, "senha": {tc.senha}}
		r := httptest.NewRequest("POST", "https://example.org/cadastro", strings.NewReader(form.Encode()))
		r.Header.Set("Origin", "https://example.org")
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		Application(nil, nil).ServeHTTP(w, r)
		body := w.Body.String()
		_, signup, _ := strings.Cut(body, `action="/cadastro"`)
		marker := regexp.MustCompile(`name="` + tc.campo + `"[^>]*aria-invalid="true" aria-describedby="field-error" autofocus>`)
		if !marker.MatchString(signup) || strings.Count(body, `aria-invalid="true"`) != 1 ||
			strings.Count(body, `id="field-error" role="alert"`) != 1 {
			t.Errorf("aviso sem vínculo único com %s no cadastro", tc.campo)
		}
		if w.Code != 400 || !strings.Contains(body, tc.aviso) || strings.Contains(body, tc.senha) ||
			!strings.Contains(body, `value="`+tc.nome+`"`) || !strings.Contains(body, `value="`+tc.email+`"`) {
			t.Errorf("resposta inesperada para %s", tc.aviso)
		}
	}
}

func TestMensagemGeralCadastro(t *testing.T) {
	h := Application(nil, nil)
	for i := 0; i < 13; i++ {
		data := url.Values{"nome": {"Ana <teste>"}, "email": {"ana@example.org"}, "senha": {"curta123"}}
		r := httptest.NewRequest("POST", "https://example.org/cadastro", strings.NewReader(data.Encode()))
		r.Header.Set("Origin", "https://example.org")
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if i < 12 {
			continue
		}
		body := w.Body.String()
		_, signup, _ := strings.Cut(body, `action="/cadastro"`)
		if w.Code != 429 || !strings.Contains(signup, `role="alert" tabindex="-1" autofocus`) ||
			!strings.Contains(signup, "Muitas tentativas.") || strings.Contains(body, "curta123") ||
			!strings.Contains(signup, "Ana &lt;teste&gt;") || !strings.Contains(signup, "ana@example.org") {
			t.Error("o aviso geral deve permanecer no cadastro com os campos seguros")
		}
	}
}
