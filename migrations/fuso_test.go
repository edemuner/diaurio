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
	"github.com/edemuner/diaurio/internal/saude"
)

func testZone(t *testing.T, db *sql.DB, request func(*http.Cookie, string, any) *httptest.ResponseRecorder, group, dog string, ana, joao, bia *http.Cookie) {
	const path = "/familias/fuso"
	const sp, manaus = "America/Sao_Paulo", "America/Manaus"
	key := func() string { b := make([]byte, 16); rand.Read(b); return hex.EncodeToString(b) }
	check := func(w *httptest.ResponseRecorder, status int, out any) {
		t.Helper()
		if w.Code != status || out != nil && json.Unmarshal(w.Body.Bytes(), out) != nil {
			t.Fatalf("esperado %d, veio %d %s", status, w.Code, w.Body)
		}
	}
	type family struct {
		ID, Fuso, Hoje string
		Administrador  bool
		Agenda         []agenda.Occurrence
	}
	home := func(c *http.Cookie) family {
		t.Helper()
		var view struct{ Familias []family }
		check(request(c, "/hoje", nil), 200, &view)
		if len(view.Familias) != 1 {
			t.Fatal("famílias inesperadas")
		}
		return view.Familias[0]
	}
	revision := func(id string) int64 {
		t.Helper()
		var rev int64
		if err := db.QueryRow("SELECT revisao FROM app.familias WHERE id=$1", id).Scan(&rev); err != nil {
			t.Fatal(err)
		}
		return rev
	}
	find := func(f family, title string) agenda.Occurrence {
		t.Helper()
		for _, o := range f.Agenda {
			if o.Title == title {
				return o
			}
		}
		t.Fatalf("ocorrência ausente: %s", title)
		return agenda.Occurrence{}
	}
	change := familia.ZoneChange{Group: group, Key: key(), Previous: sp, Zone: manaus}
	other := home(bia)
	before, isolated := revision(group), revision(other.ID)
	check(request(nil, path, change), 401, nil)
	for _, c := range []*http.Cookie{joao, bia} {
		check(request(c, path, change), 404, nil)
	}
	check(request(ana, path, map[string]string{"administrador": "true"}), 400, nil)
	check(request(ana, path, familia.ZoneChange{Group: group, Previous: sp, Zone: manaus}), 400, nil)
	check(request(ana, path, familia.ZoneChange{Group: group, Key: key(), Zone: manaus}), 400, nil)
	for _, zone := range []string{"", "Local", "localtime", "America//Manaus", "America/Inexistente", "+03:00"} {
		invalid := change
		invalid.Zone = zone
		var p struct{ Code, Field string }
		check(request(ana, path, invalid), 400, &p)
		if p.Code != "fuso_invalido" || p.Field != "fuso" {
			t.Fatal(p)
		}
	}
	if revision(group) != before {
		t.Fatal("alteração em pedido recusado")
	}
	// Uma conta que administra outra família não pode editar esta, mesmo com papel inativo.
	if _, err := db.Exec(`INSERT INTO app.membros(familia_id,usuario_id,administrador,ativo)
 SELECT $1,usuario_id,true,false FROM app.membros WHERE familia_id=$2 AND administrador`, group, other.ID); err != nil {
		t.Fatal(err)
	}
	check(request(bia, path, change), 404, nil)

	// O último dia fica além da janela inicial de reposição.
	loc, err := time.LoadLocation(sp)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().In(loc)
	end := now.AddDate(0, 0, 10).Format(time.DateOnly)
	task := agenda.Task{Group: group, Dog: dog, Key: key(), Title: "Antiga", Zone: sp, Start: now.Format(time.DateOnly) + "T08:00", End: end, Repeat: "diaria", Lead: 15}
	check(request(ana, "/tarefas", task), 200, nil)
	plan := saude.Treatment{Task: agenda.Task{Group: group, Dog: dog, Key: key(), Title: "Reserva", Start: now.Format(time.DateOnly) + "T00:30", Repeat: "unica"}, Dose: "1", Unit: "mL"}
	check(request(ana, "/tratamentos", plan), 200, nil)
	dose := find(home(joao), "Reserva")
	delay := now.Add(2 * time.Hour).Truncate(time.Minute)
	check(request(ana, "/ocorrencias", agenda.Action{Group: group, Key: key(), ID: dose.ID, Kind: "adiar", Version: 1, Alert: delay.Format("2006-01-02T15:04")}), 200, nil)
	check(request(joao, "/doses", saude.Action{Group: group, Key: key(), ID: dose.ID, Kind: "assumir", Version: 2}), 200, nil)
	old := find(home(joao), "Antiga")
	before = revision(group)
	replies := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { replies <- request(ana, path, change) }()
	}
	var first, retry familia.Result
	check(<-replies, 200, &first)
	check(<-replies, 200, &retry)
	if first.ID == "" || first != retry || revision(group) != before+1 {
		t.Fatal("reenvio ou revisão incorreta")
	}
	var author string
	if err := db.QueryRow("SELECT u.nome FROM app.operacoes p JOIN app.usuarios u ON u.id=p.autor WHERE p.id=$1 AND familia_id=$2", first.ID, group).Scan(&author); err != nil || author != "Ana" {
		t.Fatal(author, err)
	}
	reused := change
	reused.Zone = "UTC"
	check(request(ana, path, reused), 409, nil)

	// O reenvio da tarefa já gravada mantém o resultado. Um novo agendamento
	// ou adiamento baseado no formulário antigo não pode deslocar o horário.
	check(request(ana, "/tarefas", task), 200, nil)
	task.Title, task.Key = "Nova", key()
	plan.Key, plan.Zone = key(), sp
	stale := agenda.Action{Group: group, Key: key(), ID: dose.ID, Kind: "adiar", Version: 3, Alert: delay.Add(time.Hour).Format("2006-01-02T15:04"), Zone: sp}
	for path, body := range map[string]any{"/tarefas": task, "/tratamentos": plan, "/ocorrencias": stale} {
		var problem struct{ Code string }
		check(request(joao, path, body), 409, &problem)
		if problem.Code != "fuso_alterado" || revision(group) != before+1 {
			t.Fatal(path, problem)
		}
	}
	task.Zone = manaus
	check(request(joao, "/tarefas", task), 200, nil)
	for _, c := range []*http.Cookie{ana, joao} {
		f := home(c)
		if f.Fuso != manaus || f.Administrador != (c == ana) {
			t.Fatal("fuso ou autorização incorreta")
		}
		o := find(f, "Antiga")
		if o.ID != old.ID || o.Zone != sp || !o.Due.Equal(old.Due) || o.Due.Format("15:04") != "07:00" || o.Alert.Format("15:04") != "06:45" || o.End != end {
			t.Fatal(o)
		}
		n := find(f, "Nova")
		if n.Zone != manaus || n.Due.Format("15:04") != "08:00" || n.Alert.Format("15:04") != "07:45" {
			t.Fatal(n)
		}
		d := find(f, "Reserva")
		if d.ID != dose.ID || d.Version != 3 || d.Claimant != "Joao" || d.Mine != (c == joao) || !d.Due.Equal(dose.Due) || d.Due.Format("15:04") != "23:30" || !d.Delayed || !d.Alert.Equal(delay) {
			t.Fatal(d)
		}
	}
	if err := (agenda.Service{DB: db}).Refill(t.Context(), now.AddDate(0, 0, 4)); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM app.tarefas t JOIN app.ocorrencias o ON o.tarefa_id=t.id
 WHERE t.familia_id=$1 AND t.titulo='Antiga' AND t.proxima IS NULL
 AND (o.prevista AT TIME ZONE t.fuso)::time='08:00' AND (o.prevista AT TIME ZONE t.fuso)::date<=t.fim`, group).Scan(&count); err != nil || count != 11 {
		t.Fatal("fim da série original", count, err)
	}

	// Duas edições baseadas na mesma leitura. Só a primeira deve prevalecer.
	const east, west = "Pacific/Kiritimati", "Pacific/Pago_Pago"
	before = revision(group)
	for _, zone := range []string{east, west} {
		edit := familia.ZoneChange{Group: group, Key: key(), Previous: manaus, Zone: zone}
		go func() { replies <- request(ana, path, edit) }()
	}
	a, b := <-replies, <-replies
	if a.Code == 409 {
		a, b = b, a
	}
	check(a, 200, nil)
	var conflict struct{ Code string }
	check(b, 409, &conflict)
	if conflict.Code != "fuso_alterado" || revision(group) != before+1 {
		t.Fatal("edição concorrente", conflict)
	}
	current := home(joao)
	// Um reenvio tardio também não desfaz uma edição posterior.
	check(request(ana, path, change), 200, &retry)
	if retry != first || home(ana).Fuso != current.Fuso || revision(group) != before+1 {
		t.Fatal("reenvio tardio")
	}
	next := west
	if current.Fuso == west {
		next = east
	}
	check(request(ana, path, familia.ZoneChange{Group: group, Key: key(), Previous: current.Fuso, Zone: next}), 200, nil)
	if home(joao).Hoje == current.Hoje || home(bia).Fuso != sp || revision(other.ID) != isolated {
		t.Fatal("virada de data ou isolamento incorreto")
	}
	check(request(ana, path, familia.ZoneChange{Group: group, Key: key(), Previous: next, Zone: sp}), 200, nil)
}
