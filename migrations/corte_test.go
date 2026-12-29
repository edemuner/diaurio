package migrations_test

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/edemuner/diaurio/internal/agenda"
	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/saude"
)

func testCutoff(t *testing.T, db *sql.DB, request func(*http.Cookie, string, any) *httptest.ResponseRecorder, group, dog string, ana, joao, bia *http.Cookie) {
	ctx := t.Context()
	key := func() string { b := make([]byte, 16); rand.Read(b); return hex.EncodeToString(b) }
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check := func(w *httptest.ResponseRecorder, status int, out any) string {
		t.Helper()
		if w.Code != status {
			t.Fatalf("esperado %d, veio %d %s", status, w.Code, w.Body)
		}
		if out != nil {
			must(json.Unmarshal(w.Body.Bytes(), out))
		}
		return w.Body.String()
	}
	closed := func(w *httptest.ResponseRecorder) {
		t.Helper()
		var problem struct{ Code string }
		check(w, 409, &problem)
		if problem.Code != "serie_encerrada" {
			t.Fatal(problem)
		}
	}
	author, err := (familia.Service{DB: db}).User(ctx, ana.Value)
	must(err)
	loc, err := time.LoadLocation(familia.InitialZone)
	must(err)
	const minute = "2006-01-02T15:04"
	now := time.Now().In(loc)
	// Ontem às 23h30 em São Paulo já era hoje em UTC.
	cut := time.Date(now.Year(), now.Month(), now.Day()-1, 23, 30, 0, 0, loc)
	s := agenda.Service{DB: db, Clock: func() time.Time { return cut.UTC() }}
	create := func(med bool) agenda.SeriesClosure {
		t.Helper()
		task := agenda.Task{Group: group, Key: key(), Dog: dog, Title: "Exemplo C5", Repeat: "diaria",
			Start: cut.AddDate(0, 0, -1).Format(minute), Lead: 30}
		var result familia.Result
		if med {
			check(request(ana, "/tratamentos", saude.Treatment{Task: task, Dose: "1", Unit: "unidade"}), 200, &result)
		} else {
			check(request(ana, "/tarefas", task), 200, &result)
		}
		c := agenda.SeriesClosure{Group: group, Key: key()}
		must(db.QueryRow("SELECT id FROM app.tarefas WHERE operacao_id=$1", result.ID).Scan(&c.ID))
		return c
	}
	id := func(c agenda.SeriesClosure, day int) string {
		t.Helper()
		var value string
		must(db.QueryRow("SELECT id FROM app.ocorrencias WHERE tarefa_id=$1 AND prevista=$2", c.ID, cut.AddDate(0, 0, day)).Scan(&value))
		return value
	}
	home := func(user *http.Cookie) map[string]agenda.Occurrence {
		t.Helper()
		var view struct {
			Familias []struct{ Agenda []agenda.Occurrence }
		}
		check(request(user, "/hoje", nil), 200, &view)
		items := make(map[string]agenda.Occurrence)
		for _, g := range view.Familias {
			for _, o := range g.Agenda {
				items[o.ID] = o
			}
		}
		return items
	}
	const tasks, doses, closePath = "/ocorrencias", "/doses", "/tarefas/encerrar"
	task, other := create(false), create(false)
	past, exact, early := id(task, -1), id(task, 0), id(task, 2)
	delay := agenda.Action{Group: group, ID: past, Key: key(), Version: 1, Kind: "adiar", Alert: now.Add(time.Hour).Format(minute)}
	delayed := check(request(ana, tasks, delay), 200, nil)
	complete := agenda.Action{Group: group, ID: early, Key: key(), Version: 1, Kind: "concluir"}
	completed := check(request(joao, tasks, complete), 200, nil)
	_, err = s.CloseSeries(ctx, author, task)
	must(err)
	for _, user := range []*http.Cookie{ana, joao} {
		list := home(user)
		o := list[past]
		if o.TaskID != task.ID || o.CanClose || o.ClosedAt == nil || o.ClosedAt.Format(time.RFC3339) != cut.Format(time.RFC3339) ||
			o.Status != "atrasada" || o.Version != 3 || !o.Delayed || o.Alert.Format(minute) != delay.Alert {
			t.Fatal("atraso ou adiamento perdido", o)
		}
		next := list[id(other, 2)]
		if next.TaskID != other.ID || next.CanClose != (user == ana) {
			t.Fatal("identificação ou permissão incorreta para a segunda série", next)
		}
		if list[early].Author != "Joao" || list[early].Status != "concluida" || next.ID == "" || next.ClosedAt != nil {
			t.Fatal("conclusão antecipada ou outra série ausente")
		}
		for _, day := range []int{0, 1, 3} {
			if _, ok := list[id(task, day)]; ok {
				t.Fatal("pendência suspensa em Hoje", day)
			}
		}
	}
	if check(request(ana, tasks, delay), 200, nil) != delayed || check(request(joao, tasks, complete), 200, nil) != completed {
		t.Fatal("reenvio alterou uma operação anterior ao corte")
	}
	delay.Key, delay.Version, delay.Alert = key(), 3, now.Add(2*time.Hour).Format(minute)
	closed(request(ana, tasks, delay))
	complete.ID, complete.Key = exact, key()
	check(request(bia, tasks, complete), 404, nil)
	closed(request(ana, tasks, complete))
	complete.ID, complete.Version = id(task, 3), 2
	closed(request(ana, tasks, complete))
	complete.ID, complete.Version = past, 2
	var conflict struct{ Atual agenda.Occurrence }
	check(request(joao, tasks, complete), 409, &conflict)
	if conflict.Atual.ClosedAt == nil || conflict.Atual.Version != 3 {
		t.Fatal("versão desatualizada", conflict)
	}
	complete.Version = conflict.Atual.Version
	check(request(joao, tasks, complete), 200, nil)

	med := create(true)
	past, exact = id(med, -1), id(med, 0)
	review := func(id string) string { return "/doses?ocorrencia=" + id }
	action := func(id, kind string, version int) saude.Action {
		return saude.Action{Group: group, Key: key(), ID: id, Kind: kind, Version: version}
	}
	claim := action(exact, "assumir", 1)
	claimed := check(request(joao, doses, claim), 200, nil)
	var problem struct {
		Code    string
		Reserva agenda.ReservedDose
	}
	check(request(ana, closePath, med), 409, &problem)
	if problem.Code != "dose_assumida" || problem.Reserva.ID != exact || problem.Reserva.Claimant != "Joao" ||
		problem.Reserva.Due.Format(time.RFC3339) != cut.Format(time.RFC3339) {
		t.Fatal("reserva ou horário local incorreto", problem)
	}
	missing := med
	missing.ID = dog
	denied := check(request(ana, closePath, missing), 404, nil)
	for _, user := range []*http.Cookie{joao, bia} {
		if check(request(user, closePath, med), 404, nil) != denied {
			t.Fatal("detalhes da série ou reserva expostos sem permissão")
		}
	}
	check(request(joao, doses, action(exact, "liberar", 2)), 200, nil)
	_, err = s.CloseSeries(ctx, author, med)
	must(err)
	check(request(bia, review(exact), nil), 404, nil)
	closed(request(joao, review(exact), nil))
	for _, kind := range []string{"assumir", "confirmar", "liberar"} {
		closed(request(joao, doses, action(exact, kind, 3)))
	}
	if check(request(joao, doses, claim), 200, nil) != claimed {
		t.Fatal("reenvio da reserva anterior ao corte")
	}
	var unchanged bool
	must(db.QueryRow("SELECT assumida_por IS NULL AND versao=3 FROM app.ocorrencias WHERE id=$1", exact).Scan(&unchanged))
	if !unchanged {
		t.Fatal("o reenvio ou uma ação recusada mudou a dose suspensa")
	}
	check(request(joao, doses, action(past, "assumir", 1)), 409, nil)
	var r saude.Review
	check(request(joao, review(past), nil), 200, &r)
	if r.Current.ClosedAt == nil || r.Current.Version != 2 || r.Current.Status != "atrasada" {
		t.Fatal(r)
	}
	check(request(joao, doses, action(past, "assumir", r.Current.Version)), 200, nil)
	check(request(ana, doses, action(past, "confirmar", 3)), 409, nil)
	check(request(joao, doses, action(past, "liberar", 3)), 200, nil)
	check(request(joao, doses, action(past, "assumir", 4)), 200, nil)
	check(request(joao, doses, action(past, "confirmar", 5)), 200, nil)
	if o := home(ana)[past]; o.Author != "Joao" || o.Status != "concluida" || o.Claimant != "" {
		t.Fatal(o)
	}

	check(request(nil, closePath, other), 401, nil)
	check(request(ana, closePath, map[string]string{"chave": "invalida"}), 400, nil)
	result := check(request(ana, closePath, other), 200, nil)
	if check(request(ana, closePath, other), 200, nil) != result {
		t.Fatal("reenvio de encerramento alterou a operação")
	}
	other.Key = key()
	closed(request(ana, closePath, other))

	// As duas ordens de gravação são válidas. Uma reserva nunca pode
	// desaparecer para dar lugar ao encerramento.
	race := func(c agenda.SeriesClosure, a saude.Action) (error, *httptest.ResponseRecorder) {
		done := make(chan error, 1)
		go func() {
			_, err := s.CloseSeries(ctx, author, c)
			done <- err
		}()
		w := request(joao, doses, a)
		return <-done, w
	}
	reserve := create(true)
	future := id(reserve, 2)
	err, w := race(reserve, action(future, "assumir", 1))
	var blocked *agenda.ReservedDose
	if err == nil {
		closed(w)
		closed(request(ana, review(future), nil))
	} else {
		check(w, 200, nil)
		if !errors.As(err, &blocked) || blocked.ID != future || home(ana)[future].Claimant != "Joao" {
			t.Fatal("reserva perdida", err)
		}
	}
	confirm := create(true)
	future = id(confirm, 2)
	check(request(joao, doses, action(future, "assumir", 1)), 200, nil)
	confirmation := action(future, "confirmar", 2)
	err, w = race(confirm, confirmation)
	saved := check(w, 200, nil)
	if errors.As(err, &blocked) && blocked.ID == future {
		_, err = s.CloseSeries(ctx, author, confirm)
	}
	must(err)
	if check(request(joao, doses, confirmation), 200, nil) != saved {
		t.Fatal("reenvio da confirmação")
	}
	var final saude.Review
	check(request(ana, review(future), nil), 200, &final)
	if final.Current.ClosedAt == nil || final.Current.Author != "Joao" || final.Current.Done == nil ||
		final.Last == nil || final.Last.Due == nil || !final.Last.Due.Equal(final.Current.Due) {
		t.Fatal("confirmação perdida", final)
	}
}
