package web

import (
	"net/http/httptest"
	"testing"
)

func TestProtecoes(t *testing.T) {
	h := Application(nil, nil)
	for i := 0; i < 15; i++ {
		r := httptest.NewRequest("POST", "https://example.org/cadastro", nil)
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		want := 400
		switch i {
		case 0:
			want = 403
		case 1:
			r.Header.Set("Origin", "https://outro.example.org")
			want = 403
		default:
			r.Header.Set("Origin", "https://example.org")
		}
		if i == 14 {
			want = 429
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("tentativa %d: %d", i, w.Code)
		}
	}
}
