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
	"golang.org/x/crypto/argon2"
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
	password := strings.Repeat("🐶", 50)
	suffix := strings.ToLower(rand.Text())
	account := func(name string) *http.Cookie {
		data := fields{"nome": name, "email": name + suffix + "@example.org", "senha": password}
		w := request(nil, "/cadastro", data)
		check(w, 200)
		cookies := w.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatal("cadastro deve iniciar uma sessão")
		}
		c := cookies[0]
		if c.Name != "__Host-diaurio" || c.Path != "/" || !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.MaxAge != 30*86400 {
			t.Fatal("cookie inseguro")
		}
		return c
	}
	ana, joao, bia := account("Ana"), account("Joao"), account("Bia")
	t.Run("EmailJáCadastrado", func(t *testing.T) {
		w := request(nil, "/cadastro", fields{"nome": "Outra", "email": " ANA" + suffix + "@example.org ", "senha": "outra-senha-ficticia"})
		body := check(w, 409)
		var problem fields
		if err := json.Unmarshal([]byte(body), &problem); err != nil || len(problem) != 3 ||
			problem["code"] != "email_cadastrado" || problem["field"] != "email" ||
			problem["message"] != "Este e-mail já está cadastrado. Entre com ele ou use outro e-mail para criar uma conta." {
			t.Fatal("resposta incorreta para e-mail já cadastrado")
		}
		if len(w.Result().Cookies()) != 0 {
			t.Fatal("cadastro recusado devolveu cookie")
		}
		var sessions int
		if err := db.QueryRow("SELECT count(*) FROM app.sessoes s JOIN app.usuarios u ON u.id=s.usuario_id WHERE u.email=$1", "ana"+suffix+"@example.org").Scan(&sessions); err != nil || sessions != 1 {
			t.Fatal("o cadastro recusado deve manter apenas a sessão original", err)
		}
	})
	for _, zone := range []string{"", "Local", "America/Manaus"} {
		if !strings.Contains(check(request(ana, "/familias", fields{"nome": "Casa Verde", "fuso": zone}), 400), "fuso_invalido") {
			t.Fatal("o cliente não deve escolher o fuso inicial")
		}
	}
	created := check(request(ana, "/familias", fields{"nome": "Casa Verde"}), 200)
	check(request(bia, "/familias", fields{"nome": "Casa Azul", "fuso": "America/Sao_Paulo"}), 200)
	home := func(c *http.Cookie) string { return check(request(c, "/hoje", nil), 200) }
	var state struct {
		Autenticado bool
		Familias    []struct{ ID, Hoje, Fuso string }
	}
	if err := json.Unmarshal([]byte(home(ana)), &state); err != nil || !state.Autenticado || len(state.Familias) != 1 {
		t.Fatal("família ausente")
	}
	g := state.Familias[0]
	checkFamily := func(body string) {
		t.Helper()
		var result struct {
			OK      bool
			Familia string
		}
		if err := json.Unmarshal([]byte(body), &result); err != nil || !result.OK || result.Familia != g.ID {
			t.Fatal("a resposta deve identificar a família de Hoje")
		}
	}
	checkFamily(created)
	var today string
	err = db.QueryRow("SELECT to_char(now() AT TIME ZONE fuso, 'YYYY-MM-DD') FROM app.familias WHERE id=$1", g.ID).Scan(&today)
	if err != nil || g.Hoje != today || g.Fuso != "America/Sao_Paulo" {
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
	if strings.Contains(home(joao), g.ID) {
		t.Fatal("a prévia não deve aceitar o convite")
	}
	accepted := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { accepted <- request(joao, "/aceitar", token) }()
	}
	first, second := <-accepted, <-accepted
	if first.Code != 200 {
		first, second = second, first
	}
	checkFamily(check(first, 200))
	check(second, 404)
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
	results := make(chan int, 2)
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
	t.Run("Fuso", func(t *testing.T) { testZone(t, db, request, g.ID, id, ana, joao, bia) })
	t.Run("Encerramento", func(t *testing.T) { testCloseSeries(t, db, g.ID, id, suffix) })
	t.Run("Corte", func(t *testing.T) { testCutoff(t, db, request, g.ID, id, ana, joao, bia) })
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
	email := "ana" + suffix + "@example.org"
	if err := s.Reset(ctx, email, strings.Repeat("á", 7)); err != familia.ShortPassword {
		t.Fatal("redefinição com 7 caracteres", err)
	}
	if err := s.Reset(ctx, email, strings.Repeat("🐶", 51)); err != familia.LongPassword {
		t.Fatal("redefinição com 51 caracteres", err)
	}
	if _, err := s.Login(ctx, email, password); err != nil {
		t.Fatal("senha anterior perdida após redefinição recusada", err)
	}
	minimum := strings.Repeat("á🐶", 4)
	check(request(nil, "/cadastro", fields{"nome": "Lia", "email": "lia" + suffix + "@example.org", "senha": minimum}), 200)
	for _, next := range []string{minimum, strings.Repeat("🐱", 50)} {
		if err := s.Reset(ctx, email, next); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Login(ctx, email, next); err != nil {
			t.Fatal("entrada após redefinição", err)
		}
	}
	check(request(ana, "/convidar", group), 401)
	if _, err := s.Login(ctx, email, password); err != familia.Unauthorized {
		t.Fatal("senha antiga")
	}

	// Reproduz uma conta criada sob o limite anterior, sem passar pela validação atual.
	legacy := strings.Repeat("🐶", 256)
	legacyEmail := "legado" + suffix + "@example.org"
	salt := make([]byte, 16)
	rand.Read(salt)
	hash := argon2.IDKey([]byte(legacy), salt, 3, 64*1024, 2, 32)
	if _, err := db.Exec("INSERT INTO app.usuarios(nome,email,sal,senha_hash) VALUES('Leo',$1,$2,$3)", legacyEmail, salt, hash); err != nil {
		t.Fatal(err)
	}
	check(request(nil, "/entrar", fields{"email": legacyEmail, "senha": legacy}), 200)
}
