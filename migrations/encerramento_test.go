package migrations_test

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/edemuner/diaurio/internal/agenda"
	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/saude"
	"github.com/edemuner/diaurio/migrations"
)

func testCloseSeries(t *testing.T, db *sql.DB, group, dog, suffix string) {
	ctx := t.Context()
	key := func() string { b := make([]byte, 16); rand.Read(b); return hex.EncodeToString(b) }
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	user := func(name string) string {
		var id string
		must(db.QueryRow("SELECT id FROM app.usuarios WHERE email=$1", name+suffix+"@example.org").Scan(&id))
		return id
	}
	ana, joao, bia := user("ana"), user("joao"), user("bia")
	var other string
	must(db.QueryRow("SELECT familia_id FROM app.membros WHERE usuario_id=$1 AND ativo", bia).Scan(&other))
	revision := func() int64 {
		var n int64
		must(db.QueryRow("SELECT revisao FROM app.familias WHERE id=$1", group).Scan(&n))
		return n
	}

	s := agenda.Service{DB: db}
	health := saude.Service{DB: db}
	loc, err := time.LoadLocation(familia.InitialZone)
	must(err)
	const minute = "2006-01-02T15:04"
	now := time.Now().In(loc)
	start := time.Date(now.Year(), now.Month(), now.Day()-1, 23, 30, 0, 0, loc)
	task := agenda.Task{Group: group, Dog: dog, Owner: joao, Title: "Escovar", Start: start.Format(minute), Repeat: "diaria"}
	create := func(author string, task agenda.Task, treatment bool) agenda.SeriesClosure {
		t.Helper()
		task.Key = key()
		var result familia.Result
		var err error
		if treatment {
			result, err = health.Create(ctx, author, saude.Treatment{Task: task, Dose: "1", Unit: "unidade"})
		} else {
			result, err = s.Create(ctx, author, task)
		}
		must(err)
		c := agenda.SeriesClosure{Group: group, Key: key()}
		must(db.QueryRow("SELECT id FROM app.tarefas WHERE operacao_id=$1", result.ID).Scan(&c.ID))
		return c
	}
	occurrence := func(c agenda.SeriesClosure, due time.Time) string {
		var id string
		must(db.QueryRow("SELECT id FROM app.ocorrencias WHERE tarefa_id=$1 AND prevista=$2", c.ID, due).Scan(&id))
		return id
	}
	deny := func(user string, c agenda.SeriesClosure, want error) {
		t.Helper()
		if result, err := s.CloseSeries(ctx, user, c); err != want || result.ID != "" {
			t.Fatalf("encerramento deveria falhar com %v, veio %v %v", want, result, err)
		}
	}

	single := task
	single.Repeat = "unica"
	for _, treatment := range []bool{false, true} {
		deny(ana, create(ana, single, treatment), familia.Unavailable)
	}
	adminTask := create(ana, task, false)
	c := create(joao, task, false)
	before := revision()
	deny(joao, adminTask, familia.Unavailable) // atribuição sem autoria
	deny(bia, c, familia.Unavailable)
	deny(bia, agenda.SeriesClosure{Group: other, Key: key(), ID: c.ID}, familia.Unavailable)
	deny(ana, agenda.SeriesClosure{Group: group, Key: key(), ID: dog}, familia.Unavailable)
	if revision() != before {
		t.Fatal("uma recusa alterou a revisão")
	}

	// Simula reposição atrasada. O dia 12 coincide exatamente com o corte,
	// ainda no dia anterior em São Paulo quando o instante UTC vira a data.
	cut := start.AddDate(0, 0, 12)
	late := agenda.Service{DB: db, Clock: func() time.Time { return cut }}
	type reply struct {
		result familia.Result
		err    error
	}
	replies := make(chan reply, 2)
	for range 2 {
		go func() {
			result, err := late.CloseSeries(ctx, joao, c)
			replies <- reply{result, err}
		}()
	}
	first, retry := <-replies, <-replies
	must(first.err)
	must(retry.err)
	if first.result != retry.result || revision() != before+1 {
		t.Fatal("reenvio simultâneo alterou a operação")
	}
	var n int
	var last, stored time.Time
	must(db.QueryRow(`SELECT count(*),max(o.prevista),t.encerrada_em
 FROM app.tarefas t JOIN app.operacoes p ON p.id=t.encerramento_id
 JOIN app.ocorrencias o ON o.tarefa_id=t.id
 WHERE t.id=$1 AND t.proxima IS NULL AND p.autor=$2 AND p.id=$3 GROUP BY t.id`,
		c.ID, joao, first.result.ID).Scan(&n, &last, &stored))
	if n != 12 || !last.Equal(cut.AddDate(0, 0, -1)) || !stored.Equal(cut) {
		t.Fatal("reposição ou corte incorreto", n, last, stored)
	}
	deny(ana, c, agenda.AlreadyClosed)
	another := create(joao, task, false)
	another.Key = c.Key
	deny(joao, another, familia.Conflict)
	setMember := func(id string, active, admin bool) {
		_, err := db.Exec("UPDATE app.membros SET ativo=$3,administrador=$4 WHERE familia_id=$1 AND usuario_id=$2", group, id, active, admin)
		must(err)
	}
	setMember(joao, false, false)
	deny(joao, c, familia.Unavailable)
	deny(joao, another, familia.Unavailable)
	setMember(joao, true, false)

	// Mesmo com proxima nula, uma reserva passada ou futura impede encerrar.
	med := task
	med.Title, med.Repeat, med.Hours = "Tratamento", "intervalo", 48
	future := start.Add(48 * time.Hour)
	med.End = future.Format(time.DateOnly)
	treatment := create(joao, med, true)
	pastID, futureID := occurrence(treatment, start), occurrence(treatment, future)
	act := func(id, kind string, version int) {
		_, err := health.Change(ctx, joao, saude.Action{Group: group, ID: id, Key: key(), Kind: kind, Version: version})
		must(err)
	}
	act(pastID, "assumir", 1)
	act(futureID, "assumir", 1)
	blocked := func(id string, due time.Time) {
		t.Helper()
		before := revision()
		_, err := s.CloseSeries(ctx, ana, treatment)
		var dose *agenda.ReservedDose
		if !errors.As(err, &dose) || dose.ID != id || dose.Claimant != "Joao" || !dose.Due.Equal(due) || revision() != before {
			t.Fatal("reserva não preservada", err)
		}
	}
	blocked(pastID, start)
	act(pastID, "liberar", 2)
	blocked(futureID, future)
	act(futureID, "confirmar", 2)
	result, err := s.CloseSeries(ctx, ana, treatment)
	must(err)
	setMember(ana, true, false)
	deny(ana, treatment, familia.Unavailable)
	setMember(ana, true, true)
	must(db.QueryRow(`SELECT count(*) FROM app.tarefas t
 JOIN app.operacoes p ON p.id=t.encerramento_id JOIN app.ocorrencias o ON o.tarefa_id=t.id
 JOIN app.atividades a ON a.ocorrencia_id=o.id JOIN app.operacoes original ON original.id=a.operacao_id
 WHERE t.id=$1 AND t.fim=$2 AND p.id=$3 AND p.autor=$4 AND original.autor=$5
 AND a.tipo='medicamento' AND o.id=$6 AND o.prevista>t.encerrada_em`,
		treatment.ID, med.End, result.ID, ana, joao, futureID).Scan(&n))
	if n != 1 {
		t.Fatal("perda do histórico ou da data final")
	}

	count := func(id string) int {
		var n int
		must(db.QueryRow("SELECT count(*) FROM app.ocorrencias WHERE tarefa_id=$1", id).Scan(&n))
		return n
	}
	// A reposição já selecionou a série e aguarda o bloqueio da tarefa.
	// Depois da espera precisa rever o corte, mesmo antes do reinício.
	weekly := task
	weekly.Repeat = "semanal"
	race := create(joao, weekly, false)
	total := count(race.ID)
	ahead := cut.AddDate(0, 0, 30)
	worker, err := sql.Open("pgx", os.Getenv("TEST_DATABASE_URL"))
	must(err)
	defer worker.Close()
	worker.SetMaxOpenConns(1)
	var pid int
	must(worker.QueryRow("SELECT pg_backend_pid()").Scan(&pid))
	refilled := make(chan error, 1)
	closing := agenda.Service{DB: db, Clock: func() time.Time {
		go func() { refilled <- (agenda.Service{DB: worker}).Refill(ctx, ahead) }()
		deadline := time.Now().Add(10 * time.Second)
		for {
			var waiting bool
			must(db.QueryRow("SELECT cardinality(pg_blocking_pids($1)) > 0", pid).Scan(&waiting))
			if waiting {
				return time.Now()
			}
			if time.Now().After(deadline) {
				t.Fatal("a reposição não aguardou a tarefa")
			}
			time.Sleep(10 * time.Millisecond)
		}
	}}
	_, err = closing.CloseSeries(ctx, joao, race)
	must(err)
	must(<-refilled)
	if count(race.ID) != total {
		t.Fatal("reposição gerou horários depois do corte")
	}

	// Com duas chaves válidas, só o primeiro encerramento pode prevalecer.
	another.Key = key()
	before = revision()
	for _, id := range []string{joao, ana} {
		go func() {
			result, err := s.CloseSeries(ctx, id, another)
			replies <- reply{result, err}
		}()
	}
	a, b := <-replies, <-replies
	if a.err == agenda.AlreadyClosed {
		a, b = b, a
	}
	must(a.err)
	if b.err != agenda.AlreadyClosed || revision() != before+1 {
		t.Fatal("dois encerramentos", b)
	}
	open := count(adminTask.ID)
	restarted, err := sql.Open("pgx", os.Getenv("TEST_DATABASE_URL"))
	must(err)
	defer restarted.Close()
	must(migrations.Up(ctx, restarted))
	next := agenda.Service{DB: restarted}
	must(next.Refill(ctx, ahead.AddDate(0, 0, 30)))
	again, err := next.CloseSeries(ctx, joao, c)
	must(err)
	if again != first.result || count(c.ID) != 12 || count(race.ID) != total || count(adminTask.ID) <= open {
		t.Fatal("reenvio ou reposição após reinício")
	}
}
