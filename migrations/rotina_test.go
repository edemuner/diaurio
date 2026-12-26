package migrations_test

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/rotina"
)

func testRoutine(t *testing.T, db *sql.DB, request func(*http.Cookie, string, any) *httptest.ResponseRecorder, group, dog string, ana, joao, bia *http.Cookie) {
	const path = "/atividades"
	history := path + "?cao=" + dog
	check := func(w *httptest.ResponseRecorder, status int, out any) {
		t.Helper()
		if w.Code != status || !json.Valid(w.Body.Bytes()) {
			t.Fatalf("esperado %d, recebido %d %s", status, w.Code, w.Body)
		}
		if out != nil {
			if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
				t.Fatal(err)
			}
		}
	}
	key := func() string { b := make([]byte, 16); rand.Read(b); return hex.EncodeToString(b) }
	var ids = []string{dog}
	for _, name := range []string{"Lua", "Bento"} {
		var id string
		err := db.QueryRow(`INSERT INTO app.caes(id,familia_id,autor,nome,perfil)
  SELECT gen_random_uuid(),familia_id,usuario_id,$2,'{}' FROM app.membros
  WHERE familia_id=$1 AND administrador RETURNING id`, group, name).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	slices.Sort(ids)
	batch := rotina.Request{Group: group, Key: key(), Kind: "refeicao", Notes: "Nota de teste"}
	for i, id := range ids {
		grams := 100 + i
		batch.Dogs = append(batch.Dogs, rotina.Item{Dog: id, Grams: &grams})
	}
	check(request(nil, path, batch), 401, nil)
	check(request(bia, path, batch), 404, nil)
	check(request(bia, history, nil), 404, nil)
	check(request(ana, history+"&antes=x", nil), 400, nil)
	check(request(ana, path, map[string]string{"autor": "Ana"}), 400, nil)
	var count int
	total := func(want int) {
		t.Helper()
		if err := db.QueryRow("SELECT count(*) FROM app.atividades WHERE familia_id=$1", group).Scan(&count); err != nil || count != want {
			t.Fatal(count, want, err)
		}
	}
	// Falha no segundo INSERT do lote. O primeiro e a chave devem ser desfeitos.
	_, err := db.Exec("ALTER TABLE app.atividades ADD CONSTRAINT falha_teste CHECK(cao_id <> '" + ids[1] + "')")
	if err != nil {
		t.Fatal(err)
	}
	failed := request(ana, path, batch)
	if _, err := db.Exec("ALTER TABLE app.atividades DROP CONSTRAINT falha_teste"); err != nil {
		t.Fatal(err)
	}
	check(failed, 503, nil)
	total(0)
	if err := db.QueryRow("SELECT count(*) FROM app.operacoes WHERE familia_id=$1", group).Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}

	replies := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { replies <- request(ana, path, batch) }()
	}
	first, second := <-replies, <-replies
	var result familia.Result
	check(first, 200, &result)
	check(second, 200, nil)
	if result.ID == "" || first.Body.String() != second.Body.String() {
		t.Fatal("resultado divergente")
	}
	total(3)
	batch.Notes = "Outro pedido"
	check(request(ana, path, batch), 409, nil)
	for i, id := range ids {
		var page rotina.Page
		check(request(joao, path+"?cao="+id, nil), 200, &page)
		if len(page.Activities) != 1 {
			t.Fatal(page)
		}
		a := page.Activities[0]
		if a.Author != "Ana" || a.Dog != id || a.Kind != "refeicao" || a.Grams == nil || *a.Grams != 100+i || a.Notes != "Nota de teste" || a.At.Format("-07:00") != "-03:00" {
			t.Fatal(a)
		}
	}
	if strings.Contains(request(bia, "/hoje", nil).Body.String(), "Nota de teste") {
		t.Fatal("vazamento entre famílias")
	}
	batch.Key = key()
	var alert struct {
		Code   string
		Recent []rotina.Activity `json:"recentes"`
	}
	check(request(joao, path, batch), 409, &alert)
	if alert.Code != "refeicao_recente" || len(alert.Recent) != 3 {
		t.Fatal(alert)
	}
	for i, a := range alert.Recent {
		if a.Dog != ids[i] || a.Author != "Ana" {
			t.Fatal(a)
		}
		batch.Dogs[i].Confirm = a.ID
	}
	// Duas confirmações sobre a mesma versão, com ordens de seleção opostas.
	other := batch
	other.Key = key()
	other.Dogs = slices.Clone(batch.Dogs)
	slices.Reverse(other.Dogs)
	go func() { replies <- request(ana, path, other) }()
	go func() { replies <- request(joao, path, batch) }()
	first, second = <-replies, <-replies
	if first.Code == 409 {
		first, second = second, first
	}
	check(first, 200, nil)
	previous := alert.Recent[0].ID
	check(second, 409, &alert)
	if alert.Recent[0].ID == previous {
		t.Fatal("confirmação desatualizada")
	}
	total(6)

	// A janela usa tempo decorrido mesmo se o dia local mudar.
	if _, err := db.Exec(`UPDATE app.atividades SET instante=now()-interval '31 minutes' WHERE cao_id=$1`, ids[0]); err != nil {
		t.Fatal(err)
	}
	batch.Key = key()
	batch.Dogs[0].Confirm = ""
	check(request(ana, path, batch), 409, &alert)
	if len(alert.Recent) != 2 {
		t.Fatal(alert)
	}
	total(6)
	batch.Dogs = batch.Dogs[:1]
	check(request(ana, path, batch), 200, nil)
	total(7)

	walk := rotina.Request{Group: group, Kind: "passeio", Dogs: []rotina.Item{{Dog: dog}}}
	for range 20 {
		walk.Key = key()
		check(request(joao, path, walk), 200, nil)
	}
	var page, next rotina.Page
	check(request(ana, history, nil), 200, &page)
	if len(page.Activities) != 20 || page.Next != page.Activities[19].ID || page.Activities[0].Author != "Joao" {
		t.Fatal(page)
	}
	check(request(ana, history+"&antes="+page.Next, nil), 200, &next)
	if len(next.Activities) < 2 || next.Activities[0].Kind != "refeicao" || next.Next != "" {
		t.Fatal(next)
	}
}
