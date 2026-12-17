package migrations_test

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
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
	h := web.WithPush(db, slog.New(slog.NewTextHandler(io.Discard, nil)), "chave-de-teste")
	type fields = map[string]string
	request := func(cookie *http.Cookie, path string, data any) *httptest.ResponseRecorder {
		method := "POST"
		var body io.Reader
		if strings.HasPrefix(path, "/exportacao?") || path == "/hoje" || path == "/avisos" && data == nil || strings.HasPrefix(path, "/doses?") || strings.HasPrefix(path, "/atividades?") || strings.HasPrefix(path, "/despesas?") {
			method = "GET"
		} else {
			content, _ := json.Marshal(data)
			body = bytes.NewReader(content)
		}
		r := httptest.NewRequest(method, "https://example.org"+path, body)
		r.Header.Set("Origin", "https://example.org")
		r.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	check := func(w *httptest.ResponseRecorder, status int) string {
		t.Helper()
		if w.Code != status || w.Header().Get("Content-Type") != "application/json" || !json.Valid(w.Body.Bytes()) {
			t.Fatalf("recebido %d, esperado %d", w.Code, status)
		}
		return w.Body.String()
	}
	password := strings.Repeat("🐶", 256)
	suffix := strings.ToLower(rand.Text())
	account := func(name string) *http.Cookie {
		data := fields{"nome": name, "email": name + suffix + "@example.org", "senha": password}
		check(request(nil, "/cadastro", data), 200)
		delete(data, "nome")
		w := request(nil, "/entrar", data)
		check(w, 200)
		c := w.Result().Cookies()[0]
		if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
			t.Fatal("cookie inseguro")
		}
		return c
	}
	ana, joao, bia := account("Ana"), account("Joao"), account("Bia")
	create := func(c *http.Cookie, name string) {
		check(request(c, "/familias", fields{"nome": name, "fuso": "America/Sao_Paulo"}), 200)
	}
	create(ana, "Casa Verde")
	create(bia, "Casa Azul")
	home := func(c *http.Cookie) string { return check(request(c, "/hoje", nil), 200) }
	var state struct {
		Autenticado bool
		Familias    []struct{ ID, Hoje string }
	}
	if err := json.Unmarshal([]byte(home(ana)), &state); err != nil || !state.Autenticado || len(state.Familias) != 1 {
		t.Fatal("família ausente")
	}
	g := state.Familias[0]
	var today string
	err = db.QueryRow("SELECT to_char(now() AT TIME ZONE fuso, 'YYYY-MM-DD') FROM app.familias WHERE id=$1", g.ID).Scan(&today)
	if err != nil || g.Hoje != today {
		t.Fatal("data local incorreta")
	}
	group := fields{"familia": g.ID}
	invite := func() fields {
		body := check(request(ana, "/convidar", group), 200)
		var token fields
		if err := json.Unmarshal([]byte(body), &token); err != nil || token["convite"] == "" {
			t.Fatal("convite ausente")
		}
		return token
	}
	check(request(nil, "/convidar", group), 401)
	check(request(bia, "/convidar", group), 404)
	expired := invite()
	if _, err := db.Exec("UPDATE app.convites SET expira=now() WHERE familia_id=$1", g.ID); err != nil {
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
	if !(a == 200 && b == 404 || a == 404 && b == 200) {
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
	// O autor vem da sessão. Reenviar a pesagem simultaneamente não duplica o registro.
	key := func() string {
		b := make([]byte, 16)
		rand.Read(b)
		return hex.EncodeToString(b)
	}
	dogKey, weightKey := key(), key()
	profile := fields{"familia": g.ID, "chave": dogKey, "nome": "Mel"}
	check(request(bia, "/caes", profile), 404)
	check(request(ana, "/caes", profile), 200)
	check(request(ana, "/caes", profile), 200)
	var id string
	if err := db.QueryRow("SELECT id FROM app.caes WHERE familia_id=$1 AND autor=(SELECT id FROM app.usuarios WHERE nome='Ana' AND email=$2)", g.ID, "ana"+suffix+"@example.org").Scan(&id); err != nil {
		t.Fatal(err)
	}
	weight := fields{"cao": id, "data": today, "peso": "8,125", "chave": weightKey}
	check(request(bia, "/pesagens", weight), 404)
	for range 2 {
		go func() { results <- request(joao, "/pesagens", weight).Code }()
	}
	if a, b := <-results, <-results; a != 200 || b != 200 {
		t.Fatal(a, b)
	}
	check(request(ana, "/pesagens", weight), 409)
	var count int
	if err := db.QueryRow("SELECT count(*) FROM app.pesagens p JOIN app.usuarios u ON u.id=p.autor WHERE p.cao_id=$1 AND u.email=$2 AND dia=$3 AND gramas=8125", id, "joao"+suffix+"@example.org", today).Scan(&count); err != nil || count != 1 {
		t.Fatal("autoria, data ou quantidade de pesagens incorreta", err)
	}
	if !strings.Contains(home(ana), "8,125") || strings.Contains(home(bia), id) {
		t.Fatal("visibilidade incorreta da pesagem")
	}
	t.Run("Rotina", func(t *testing.T) {
		testRoutine(t, db, request, g.ID, id, ana, joao, bia)
	})
	t.Run("Agenda", func(t *testing.T) {
		testAgenda(t, db, request, g.ID, id, ana, joao, bia)
	})
	t.Run("Medicamentos", func(t *testing.T) {
		testDoses(t, db, request, g.ID, id, ana, joao, bia)
	})
	t.Run("Despesas", func(t *testing.T) { testExpenses(t, db, request, g.ID, today, ana, joao, bia) })
	t.Run("Exportação", func(t *testing.T) { testExport(t, db, request, g.ID, id, ana, joao, bia) })
	t.Run("Avisos", func(t *testing.T) { testPush(t, db, request, g.ID, id, ana, joao, bia) })
	if _, err := db.Exec("UPDATE app.membros SET ativo=false WHERE familia_id=$1 AND NOT administrador", g.ID); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(home(joao), "Casa Verde") {
		t.Fatal("acesso inativo")
	}
	check(request(joao, "/atividades?cao="+id, nil), 404)
	check(request(joao, "/exportacao?familia="+g.ID, nil), 404)
	check(request(joao, "/despesas?familia="+g.ID+"&mes="+today[:7], nil), 404)
	check(request(joao, "/sair", fields{}), 200)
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
