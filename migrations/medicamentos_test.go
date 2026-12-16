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
	"github.com/edemuner/diaurio/internal/rotina"
	"github.com/edemuner/diaurio/internal/saude"
)

func testDoses(t *testing.T, db *sql.DB, request func(*http.Cookie, string, any) *httptest.ResponseRecorder, group, dog string, ana, joao, bia *http.Cookie) {
	key := func() string { b := make([]byte, 16); rand.Read(b); return hex.EncodeToString(b) }
	check := func(w *httptest.ResponseRecorder, status int, out any) {
		t.Helper()
		if w.Code != status || out != nil && json.Unmarshal(w.Body.Bytes(), out) != nil {
			t.Fatalf("esperado %d, veio %d %s", status, w.Code, w.Body)
		}
	}
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	today := time.Now().In(loc)
	plan := saude.Treatment{Task: agenda.Task{Group: group, Dog: dog, Title: "Exemplo", Key: key(), Start: today.AddDate(0, 0, -1).Format(time.DateOnly) + "T23:50", Repeat: "diaria", End: today.Format(time.DateOnly), Lead: 20}, Dose: "0,125", Unit: "mL"}
	check(request(bia, "/tratamentos", plan), 404, nil)
	check(request(ana, "/tratamentos", plan), 200, nil)
	check(request(ana, "/tratamentos", plan), 200, nil)
	plan.Dose = "2"
	check(request(ana, "/tratamentos", plan), 409, nil)
	var home struct {
		Familias []struct{ Agenda []agenda.Occurrence }
	}
	check(request(joao, "/hoje", nil), 200, &home)
	var doses []agenda.Occurrence
	var task string
	for _, item := range home.Familias[0].Agenda {
		if item.Dose != "" {
			doses = append(doses, item)
		} else if item.Done == nil {
			task = item.ID
		}
	}
	if len(doses) != 2 || doses[1].End != plan.End || doses[1].Due.Format(time.DateOnly) != plan.End || doses[1].Alert.Format("15:04") != "23:30" {
		t.Fatal(doses)
	}
	id := doses[0].ID
	url := "/doses?ocorrencia=" + id
	check(request(nil, url, nil), 401, nil)
	check(request(bia, url, nil), 404, nil)
	check(request(ana, "/doses?ocorrencia="+task, nil), 404, nil)
	var review saude.Review
	check(request(ana, url, nil), 200, &review)
	if review.Last != nil || review.Current.Dose != "0.125" || review.Current.Unit != "mL" || review.Dog == "" {
		t.Fatal(review)
	}
	check(request(ana, "/ocorrencias", agenda.Action{Group: group, Key: key(), ID: id, Version: 1, Kind: "concluir"}), 400, nil)
	action := func(kind string, v int) saude.Action {
		return saude.Action{Group: group, Key: key(), ID: id, Version: v, Kind: kind}
	}
	check(request(ana, "/doses", action("confirmar", 1)), 409, nil)
	claim := action("assumir", 1)
	check(request(bia, "/doses", claim), 404, nil)
	check(request(ana, "/doses", claim), 200, nil)
	check(request(joao, "/doses", action("liberar", 2)), 409, nil)
	check(request(ana, "/doses", action("liberar", 2)), 200, nil)
	check(request(ana, "/doses", action("confirmar", 2)), 409, nil)
	// Um reenvio de uma ação antiga não deve assumir de novo.
	check(request(ana, "/doses", claim), 200, nil)
	check(request(joao, url, nil), 200, &review)
	if review.Current.Version != 3 || review.Current.Claimant != "" || review.Last != nil {
		t.Fatal(review)
	}
	claim = action("assumir", 3)
	concurrent := func(c1, c2 *http.Cookie, a1, a2 saude.Action) (*http.Cookie, *http.Cookie, agenda.Occurrence) {
		t.Helper()
		replies := make(chan *httptest.ResponseRecorder, 1)
		go func() { replies <- request(c1, "/doses", a1) }()
		second := request(c2, "/doses", a2)
		first := <-replies
		if first.Code == 409 {
			first, second = second, first
			c1, c2 = c2, c1
		}
		check(first, 200, nil)
		var conflict struct{ Atual agenda.Occurrence }
		check(second, 409, &conflict)
		return c1, c2, conflict.Atual
	}
	winner, other, current := concurrent(ana, joao, claim, claim)
	if current.Mine || current.Claimant == "" || current.Version != 4 || current.Done != nil {
		t.Fatal(current)
	}
	if err := (agenda.Service{DB: db}).Refill(t.Context(), today.AddDate(0, 0, 10)); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow("SELECT count(*) FROM app.ocorrencias WHERE tarefa_id=(SELECT tarefa_id FROM app.ocorrencias WHERE id=$1)", id).Scan(&n); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	check(request(winner, url, nil), 200, &review)
	if !review.Current.Mine || review.Last != nil {
		t.Fatal(review)
	}
	check(request(other, "/doses", action("confirmar", 4)), 409, nil)
	a, b := action("confirmar", 4), action("confirmar", 4)
	a.Notes, b.Notes = "teste", "teste"
	_, _, done := concurrent(winner, winner, a, b)
	if done.Author != current.Claimant || done.Done == nil || done.Claimant != "" {
		t.Fatal(done)
	}
	codes := request(winner, "/doses", a).Code + request(winner, "/doses", b).Code
	if codes != 200+409 {
		t.Fatal("reenvio da administração", codes)
	}
	var page rotina.Page
	check(request(other, "/atividades?cao="+dog, nil), 200, &page)
	last := page.Activities[0]
	if last.Kind != "medicamento" || last.Dose != "0.125" || last.Unit != "mL" || last.Medicine != plan.Title || last.Notes != "teste" || last.Author != done.Author || last.Due == nil || !last.Due.Equal(doses[0].Due) || page.Activities[1].Kind == "medicamento" {
		t.Fatal(last)
	}
	var next saude.Review
	check(request(other, "/doses?ocorrencia="+doses[1].ID, nil), 200, &next)
	if next.Last == nil || next.Last.ID != last.ID || next.Current.Version != 1 || next.Current.Done != nil {
		t.Fatal(next)
	}
}
