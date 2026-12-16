package migrations_test

import (
	"crypto/rand"
	"database/sql"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/web"
	"github.com/edemuner/diaurio/migrations"
)

func TestFamilias(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("exige PostgreSQL de teste")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := t.Context()
	if err = migrations.Up(ctx, db); err != nil {
		t.Fatal(err)
	}
	h := web.Application(db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	request := func(cookie *http.Cookie, path string, data url.Values) *httptest.ResponseRecorder {
		method := "POST"
		if path == "/" {
			method = "GET"
		}
		r := httptest.NewRequest(method, "https://example.org"+path, strings.NewReader(data.Encode()))
		r.Header.Set("Origin", "https://example.org")
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	check := func(w *httptest.ResponseRecorder, status int) string {
		t.Helper()
		if w.Code != status {
			t.Fatalf("recebido %d, esperado %d", w.Code, status)
		}
		return w.Body.String()
	}
	password := strings.Repeat("🐶", 256)
	suffix := rand.Text()
	account := func(name string) *http.Cookie {
		data := url.Values{"nome": {name}, "email": {name + suffix + "@example.org"}, "senha": {password}}
		check(request(nil, "/cadastro", data), 200)
		w := request(nil, "/entrar", data)
		check(w, 303)
		c := w.Result().Cookies()[0]
		if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
			t.Fatal("cookie inseguro")
		}
		return c
	}
	ana, joao, bia := account("Ana"), account("Joao"), account("Bia")
	create := func(c *http.Cookie, name string) {
		check(request(c, "/familias", url.Values{"nome": {name}, "fuso": {"America/Sao_Paulo"}}), 303)
	}
	create(ana, "Casa Verde")
	create(bia, "Casa Azul")
	field := func(body, pattern string) string {
		match := regexp.MustCompile(pattern).FindStringSubmatch(body)
		if len(match) != 2 {
			t.Fatal("campo ausente", pattern)
		}
		return match[1]
	}
	home := func(c *http.Cookie) string { return check(request(c, "/", nil), 200) }
	group := url.Values{"familia": {field(home(ana), `name="familia" value="([^"]+)"`)}}
	invite := func() url.Values {
		body := check(request(ana, "/convidar", group), 200)
		return url.Values{"convite": {field(body, `id="link" value="([^"]+)"`)}}
	}
	check(request(nil, "/convidar", group), 401)
	check(request(bia, "/convidar", group), 404)
	expired := invite()
	if _, err := db.Exec("UPDATE app.convites SET expira=now() WHERE familia_id=$1", group.Get("familia")); err != nil {
		t.Fatal(err)
	}
	check(request(joao, "/aceitar", expired), 404)
	token := invite()
	if !strings.Contains(check(request(joao, "/conferir", token), 200), "Casa Verde") {
		t.Fatal("prévia ausente")
	}
	results := make(chan int, 2)
	for range 2 {
		go func() { results <- request(joao, "/aceitar", token).Code }()
	}
	a, b := <-results, <-results
	if !(a == 303 && b == 404 || a == 404 && b == 303) {
		t.Fatal(a, b)
	}
	check(request(bia, "/aceitar", token), 404)
	check(request(joao, "/convidar", group), 404)
	for _, c := range []*http.Cookie{ana, joao} {
		body := home(c)
		if !strings.Contains(body, "Joao") || !strings.Contains(body, "Ana") || strings.Contains(body, "Casa Azul") {
			t.Fatal("membros incorretos")
		}
	}
	if strings.Contains(home(bia), "Casa Verde") {
		t.Fatal("vazamento entre famílias")
	}
	if _, err := db.Exec("UPDATE app.membros SET ativo=false WHERE familia_id=$1 AND NOT administrador", group.Get("familia")); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(home(joao), "Casa Verde") {
		t.Fatal("acesso inativo")
	}
	check(request(joao, "/sair", nil), 303)
	check(request(joao, "/convidar", group), 401)
	s := familia.Service{DB: db}
	if err := s.Reset(ctx, "ana"+suffix+"@example.org", strings.Repeat("á", 11)); err != familia.ShortPassword {
		t.Fatal("redefinição aceitou menos de 12 caracteres")
	}
	if err := s.Reset(ctx, "ana"+suffix+"@example.org", strings.Repeat("á", 12)); err != nil {
		t.Fatal(err)
	}
	check(request(ana, "/convidar", group), 401)
	if _, err := s.Login(ctx, "ana"+suffix+"@example.org", password); err != familia.Unauthorized {
		t.Fatal("senha antiga")
	}
}
