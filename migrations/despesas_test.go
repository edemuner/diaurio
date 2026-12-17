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
	"time"

	"github.com/edemuner/diaurio/internal/despesas"
	"github.com/edemuner/diaurio/internal/familia"
)

func testExpenses(t *testing.T, db *sql.DB, request func(*http.Cookie, string, any) *httptest.ResponseRecorder, group, today string, ana, joao, bia *http.Cookie) {
	const path = "/despesas"
	list := path + "?familia=" + group + "&mes="
	check := func(w *httptest.ResponseRecorder, status int) string {
		t.Helper()
		if w.Code != status || !json.Valid(w.Body.Bytes()) {
			t.Fatalf("esperado %d, recebido %d %s", status, w.Code, w.Body)
		}
		return w.Body.String()
	}
	user := func(cookie *http.Cookie) string {
		id, err := (familia.Service{DB: db}).User(t.Context(), cookie.Value)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	key := func() string { b := make([]byte, 16); rand.Read(b); return hex.EncodeToString(b) }
	var ids string
	if err := db.QueryRow("SELECT string_agg(id::text,',' ORDER BY id) FROM app.caes WHERE familia_id=$1", group).Scan(&ids); err != nil {
		t.Fatal(err)
	}
	dogs := strings.Split(ids, ",")
	if len(dogs) != 3 {
		t.Fatal(dogs)
	}
	var foreign string
	if err := db.QueryRow(`INSERT INTO app.caes(id,familia_id,autor,nome,perfil)
 SELECT gen_random_uuid(),familia_id,usuario_id,'Sol','{}' FROM app.membros WHERE usuario_id=$1 RETURNING id`, user(bia)).Scan(&foreign); err != nil {
		t.Fatal(err)
	}
	r := despesas.Request{Group: group, Key: key(), Date: today, Category: "Ração", Value: "90,02", Payer: user(joao), Dogs: dogs}
	month := today[:7]
	check(request(nil, path, r), 401)
	check(request(nil, list+month, nil), 401)
	check(request(bia, path, r), 404)
	check(request(bia, list+month, nil), 404)
	check(request(ana, list+"2024-13", nil), 400)
	check(request(ana, path, map[string]string{"autor": "Ana"}), 400)
	for _, mutate := range []func(*despesas.Request){
		func(v *despesas.Request) { v.Value = "1,001" },
		func(v *despesas.Request) { v.Dogs = nil },
		func(v *despesas.Request) { v.Dogs = []string{dogs[0], dogs[1], dogs[0]} },
		func(v *despesas.Request) { v.Category = "Inválida" },
		func(v *despesas.Request) { v.Date = "9999-01-01" },
	} {
		invalid := r
		mutate(&invalid)
		check(request(ana, path, invalid), 400)
	}
	invalid := r
	invalid.Payer = user(bia)
	check(request(ana, path, invalid), 404)
	invalid = r
	invalid.Dogs = []string{dogs[0], foreign}
	check(request(ana, path, invalid), 404)
	read := func(m string) despesas.Month {
		var result despesas.Month
		if err := json.Unmarshal([]byte(check(request(joao, list+m, nil), 200)), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	if page := read(month); page.Total != 0 || page.Expenses == nil || len(page.Expenses) != 0 {
		t.Fatal(page)
	}
	// A cota válida e a chave do pedido misto também precisam ter sido desfeitas.
	reversed := r
	reversed.Dogs = slices.Clone(dogs)
	slices.Reverse(reversed.Dogs)
	replies := make(chan *httptest.ResponseRecorder, 2)
	go func() { replies <- request(ana, path, r) }()
	go func() { replies <- request(ana, path, reversed) }()
	if check(<-replies, 200) != check(<-replies, 200) {
		t.Fatal("operações diferentes")
	}
	r.Value = "91"
	check(request(ana, path, r), 409)
	page := read(month)
	if page.Total != 9002 || len(page.Expenses) != 1 {
		t.Fatal(page)
	}
	e := page.Expenses[0]
	if e.Author != "Ana" || e.Payer != "Joao" || e.Date != today || e.Category != "Ração" || e.Cents != 9002 || len(e.Shares) != 3 {
		t.Fatal(e)
	}
	for i, want := range []int64{3001, 3001, 3000} {
		if e.Shares[i].Dog != dogs[i] || e.Shares[i].Cents != want {
			t.Fatal(e)
		}
	}
	if !strings.Contains(check(request(joao, "/hoje", nil), 200), `"gastos_centavos":9002`) || !strings.Contains(check(request(bia, "/hoje", nil), 200), `"gastos_centavos":0`) {
		t.Fatal("total em Hoje")
	}
	for _, day := range []string{"2023-12-31", "2024-01-01", "2024-01-31", "2024-02-01"} {
		r.Key, r.Date, r.Value, r.Dogs = key(), day, "0,05", dogs[:1]
		check(request(joao, path, r), 200)
	}
	at := time.Date(2024, 1, 1, 0, 30, 0, 0, time.UTC)
	for _, local := range []time.Time{at, at.In(time.FixedZone("UTC-3", -3*3600))} {
		want := int64(10)
		if local.Year() == 2023 {
			want = 5
		}
		result := read(local.Format("2006-01"))
		total, err := (despesas.Service{DB: db}).Total(t.Context(), user(ana), group, local)
		if err != nil || total != want || result.Total != want || result.Expenses[0].Shares[0].Cents != 5 {
			t.Fatal(result, total, err)
		}
	}
}
