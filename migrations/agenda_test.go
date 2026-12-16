package migrations_test

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/edemuner/diaurio/internal/agenda"
	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/rotina"
)

func testAgenda(t *testing.T, db *sql.DB, request func(*http.Cookie, string, any) *httptest.ResponseRecorder, group, dog string, ana, joao, bia *http.Cookie) {
	key := func() string { b := make([]byte, 16); rand.Read(b); return hex.EncodeToString(b) }
	check := func(w *httptest.ResponseRecorder, status int, out any) {
		t.Helper()
		if w.Code != status || out != nil && json.Unmarshal(w.Body.Bytes(), out) != nil {
			t.Fatalf("esperado %d, veio %d %s", status, w.Code, w.Body)
		}
	}
	home := func(c *http.Cookie) ([]familia.Member, []agenda.Occurrence) {
		var view struct {
			Familias []struct {
				Membros []familia.Member
				Agenda  []agenda.Occurrence
			}
		}
		check(request(c, "/hoje", nil), 200, &view)
		return view.Familias[0].Membros, view.Familias[0].Agenda
	}
	members, _ := home(ana)
	others, _ := home(bia)
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().In(loc)
	yesterday := now.AddDate(0, 0, -1)
	const minute = "2006-01-02T15:04"
	task := agenda.Task{Group: group, Key: key(), Dog: dog, Owner: others[0].ID, Title: "Escovar", Start: yesterday.Format(minute), Repeat: "diaria", Lead: 15, End: now.AddDate(0, 0, 1).Format(time.DateOnly)}
	const create = "/tarefas"
	const change = "/ocorrencias"
	check(request(nil, create, task), 401, nil)
	check(request(ana, create, task), 404, nil)
	task.Owner = members[1].ID
	check(request(bia, create, task), 404, nil)
	replies := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { replies <- request(ana, create, task) }()
	}
	one, two := <-replies, <-replies
	check(one, 200, nil)
	check(two, 200, nil)
	if one.Body.String() != two.Body.String() {
		t.Fatal("criação duplicada")
	}
	task.Title = "Alterada"
	check(request(ana, create, task), 409, nil)
	_, list := home(joao)
	if len(list) != 3 || list[0].Owner != "Joao" || list[0].Status != "atrasada" || list[0].Due.Sub(list[0].Alert) != 15*time.Minute || list[0].Due.Format(minute) != task.Start {
		t.Fatal(list)
	}
	if _, leak := home(bia); len(leak) != 0 {
		t.Fatal(leak)
	}
	action := agenda.Action{Group: group, Key: key(), ID: list[0].ID, Kind: "adiar", Version: 1, Alert: task.Start}
	check(request(ana, change, action), 400, nil)
	action.Alert = now.Add(time.Hour).Format(minute)
	check(request(bia, change, action), 404, nil)
	check(request(ana, change, action), 200, nil)
	check(request(ana, change, action), 200, nil)
	_, updated := home(joao)
	if updated[0].Alert.Format(minute) != action.Alert || updated[0].Version != 2 || !updated[0].Due.Equal(list[0].Due) || !updated[1].Alert.Equal(list[1].Alert) {
		t.Fatal(updated)
	}
	action.Kind, action.Alert, action.Key = "concluir", "", key()
	check(request(joao, change, action), 409, nil)
	action.Version = 2
	go func() { replies <- request(ana, change, action) }()
	go func() { replies <- request(joao, change, action) }()
	one, two = <-replies, <-replies
	winner, author := ana, "Ana"
	if one.Code == 409 {
		one, two = two, one
	}
	check(one, 200, nil)
	var conflict struct{ Atual agenda.Occurrence }
	check(two, 409, &conflict)
	if conflict.Atual.Author == "Joao" {
		winner, author = joao, "Joao"
	}
	if conflict.Atual.Status != "concluida" || conflict.Atual.Author != author {
		t.Fatal(conflict)
	}
	retry := request(winner, change, action)
	check(retry, 200, nil)
	if retry.Body.String() != one.Body.String() {
		t.Fatal("reenvio da conclusão")
	}
	var history rotina.Page
	check(request(ana, "/atividades?cao="+dog, nil), 200, &history)
	last := history.Activities[0]
	if last.Kind != "tarefa" || last.Author != author || last.Notes != "Escovar" || last.Due == nil || !last.Due.Equal(list[0].Due) || history.Activities[1].Kind == "tarefa" {
		t.Fatal(history)
	}
	s := agenda.Service{DB: db}
	midnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, loc)
	before, err := s.List(t.Context(), members[0].ID, group, midnight.Add(-time.Second))
	if err != nil || len(before) != 3 || before[0].Status != "concluida" {
		t.Fatal(before, err)
	}
	after, err := s.List(t.Context(), members[0].ID, group, midnight)
	if err != nil || len(after) != 2 || after[0].Status != "atrasada" {
		t.Fatal(after, err)
	}
	task.Key, task.Repeat, task.Hours = key(), "intervalo", 12
	task.End = ""
	check(request(ana, create, task), 200, nil)
	count := func() int {
		var n int
		if err := db.QueryRow("SELECT count(*) FROM app.ocorrencias WHERE familia_id=$1", group).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	initial := count()
	errors := make(chan error, 2)
	for range 2 {
		go func() { errors <- s.Refill(t.Context(), now.Add(48*time.Hour)) }()
	}
	for range 2 {
		if err := <-errors; err != nil {
			t.Fatal(err)
		}
	}
	if n := count(); n != initial+4 {
		t.Fatal("reposição concorrente", initial, n)
	}
}
