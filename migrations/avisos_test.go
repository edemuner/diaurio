package migrations_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/edemuner/diaurio/internal/agenda"
	"github.com/edemuner/diaurio/internal/avisos"
	"github.com/edemuner/diaurio/internal/familia"
)

func testPush(t *testing.T, db *sql.DB, request func(*http.Cookie, string, any) *httptest.ResponseRecorder, group, dog string, ana, joao, bia *http.Cookie) {
	ctx := t.Context()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	// Isolar os horários das etapas anteriores, inclusive na virada do dia.
	exec("UPDATE app.ocorrencias SET aviso=now()+interval '1 day' WHERE familia_id=$1", group)
	check := func(cookie *http.Cookie, path string, data any, status int) string {
		t.Helper()
		w := request(cookie, path, data)
		if w.Code != status {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	const path = "/avisos"
	check(nil, path, nil, 401)
	check(ana, path, map[string]string{"endpoint": "https://localhost/x"}, 400)
	endpoints := map[*http.Cookie]string{}
	for _, person := range []*http.Cookie{ana, joao, bia} {
		_, public, err := webpush.GenerateVAPIDKeys()
		if err != nil {
			t.Fatal(err)
		}
		endpoints[person] = "https://fcm.googleapis.com/" + rand.Text()
		sub := webpush.Subscription{Endpoint: endpoints[person], Keys: webpush.Keys{P256dh: public, Auth: base64.RawURLEncoding.EncodeToString(make([]byte, 16))}}
		for range 2 {
			check(person, path, sub, 200)
		}
		if !strings.Contains(check(person, path, nil, 200), `"ativo":true`) {
			t.Fatal("assinatura ausente")
		}
	}
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	owner, err := (familia.Service{DB: db}).User(ctx, joao.Value)
	if err != nil {
		t.Fatal(err)
	}
	key := func() string { b := make([]byte, 16); rand.Read(b); return hex.EncodeToString(b) }
	task := agenda.Task{Group: group, Dog: dog, Owner: owner, Title: "Aviso", Repeat: "unica", Start: time.Now().In(loc).Add(15 * time.Minute).Format("2006-01-02T15:04"), Lead: 15}
	create := func() string {
		t.Helper()
		task.Key = key()
		check(ana, "/tarefas", task, 200)
		var id string
		if err := db.QueryRow(`SELECT o.id FROM app.ocorrencias o JOIN app.tarefas t ON t.id=o.tarefa_id JOIN app.operacoes p ON p.id=t.operacao_id WHERE p.chave=$1 AND prevista>now() AND aviso<=now()`, task.Key).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	run := func(kind string, person *http.Cookie, status int) string {
		t.Helper()
		var id string
		q := avisos.Queue{DB: db, Log: slog.New(slog.DiscardHandler), Send: func(_ context.Context, d avisos.Delivery) int {
			if id != "" || d.Kind != kind || d.Subscription.Endpoint != endpoints[person] || d.TTL <= 0 {
				t.Fatal("destinatário, prazo, evento ou quantidade incorreta")
			}
			id = d.ID
			return status
		}}
		if err := q.Process(ctx); err != nil {
			t.Fatal(err)
		}
		if (id == "") != (kind == "") {
			t.Fatal("entrega inesperada")
		}
		return id
	}
	retry := func() { exec("UPDATE app.avisos SET proxima=now() WHERE familia_id=$1 AND estado='pendente'", group) }
	id := create()
	first := run("lembrete", joao, 503)
	check(ana, "/familias/fuso", familia.ZoneChange{Group: group, Key: key(), Previous: "America/Sao_Paulo", Zone: "America/Manaus"}, 200)
	run("", nil, 0)
	retry()
	if run("lembrete", joao, 201) != first {
		t.Fatal("reenvio distinto")
	}
	check(ana, "/familias/fuso", familia.ZoneChange{Group: group, Key: key(), Previous: "America/Manaus", Zone: "America/Sao_Paulo"}, 200)
	run("", nil, 0)
	complete := agenda.Action{Group: group, ID: id, Key: key(), Kind: "concluir", Version: 1}
	for range 2 {
		check(joao, "/ocorrencias", complete, 200)
	}
	run("conclusao", ana, 201)
	run("", nil, 0)
	id = create()
	run("lembrete", joao, 503)
	check(ana, "/ocorrencias", agenda.Action{Group: group, ID: id, Key: key(), Kind: "adiar", Version: 1, Alert: time.Now().In(loc).Add(time.Hour).Format("2006-01-02T15:04")}, 200)
	retry()
	run("", nil, 0)
	complete.ID, complete.Key = create(), key()
	run("lembrete", joao, 503)
	check(joao, "/ocorrencias", complete, 200)
	retry()
	run("conclusao", ana, 410)
	if !strings.Contains(check(ana, path, nil, 200), `"ativo":false`) {
		t.Fatal("assinatura expirada")
	}
	create()
	run("lembrete", joao, 503)
	exec("UPDATE app.membros SET ativo=false WHERE familia_id=$1 AND usuario_id=$2", group, owner)
	retry()
	run("", nil, 0)
	check(bia, "/avisos/desativar", map[string]string{}, 200)
	if !strings.Contains(check(bia, path, nil, 200), `"ativo":false`) {
		t.Fatal("assinatura não removida")
	}
}
