package migrations_test

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testExport(t *testing.T, db *sql.DB, request func(*http.Cookie, string, any) *httptest.ResponseRecorder, group, dog string, ana, joao, bia *http.Cookie) {
	path := "/exportacao?familia=" + group
	for c, code := range map[*http.Cookie]int{nil: 401, bia: 404} {
		if w := request(c, path, nil); w.Code != code || !json.Valid(w.Body.Bytes()) {
			t.Fatal(w.Code)
		}
	}
	if _, err := db.Exec(`UPDATE app.caes SET perfil=jsonb_set(perfil,'{Notes}','" =1+1"') WHERE id=$1`, dog); err != nil {
		t.Fatal(err)
	}
	w := request(ana, path, nil)
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/zip" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(w.Code)
	}
	if !bytes.Equal(w.Body.Bytes(), request(joao, path, nil).Body.Bytes()) {
		t.Fatal("exportações divergentes")
	}
	reader, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if len(reader.File) != 24 {
		t.Fatal(len(reader.File))
	}
	for _, file := range reader.File {
		r, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		for _, private := range []string{"Casa Azul", "Sol", "@example.org", "senha_hash", "pedido_hash", "token_hash", "endpoint", "chave"} {
			if bytes.Contains(data, []byte(private)) {
				t.Fatal("campo privado ou de outra família", file.Name, private)
			}
		}
		if strings.HasSuffix(file.Name, ".json") {
			var rows []map[string]any
			if err = json.Unmarshal(data, &rows); err != nil || len(rows) == 0 {
				t.Fatal(file.Name, err)
			}
			if file.Name == "caes.json" && (len(rows) != 3 || !bytes.Contains(data, []byte(`" =1+1"`))) {
				t.Fatal(file.Name)
			}
		} else {
			rows, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
			if err != nil || len(rows) < 2 {
				t.Fatal(file.Name, err)
			}
			if file.Name == "caes.csv" && !bytes.Contains(data, []byte("' =1+1")) {
				t.Fatal("fórmula no CSV")
			}
		}
	}
	if _, err = db.Exec("UPDATE app.caes SET foto=repeat('a',64)||'.jpg' WHERE id=$1", dog); err != nil {
		t.Fatal(err)
	}
	if failed := request(ana, path, nil); failed.Code != 503 || !json.Valid(failed.Body.Bytes()) {
		t.Fatal("foto ausente", failed.Code)
	}
	if _, err = db.Exec("UPDATE app.caes SET foto=NULL WHERE id=$1", dog); err != nil {
		t.Fatal(err)
	}
}
