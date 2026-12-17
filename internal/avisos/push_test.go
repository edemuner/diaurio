package avisos

import (
	"bytes"
	"encoding/base64"
	"io"
	"net/http"
	"strings"
	"testing"

	webpush "github.com/SherClockHolmes/webpush-go"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) Do(r *http.Request) (*http.Response, error) { return f(r) }

func TestPush(t *testing.T) {
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Configure(private, ""); err == nil {
		t.Fatal("faltou contato")
	}
	p, err := Configure(private, "teste@example.org")
	if err != nil || p.Public != public {
		t.Fatal("configuração inválida")
	}
	_, dh, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	s := webpush.Subscription{Keys: webpush.Keys{P256dh: dh, Auth: base64.RawURLEncoding.EncodeToString(make([]byte, 16))}}
	for _, endpoint := range []string{"http://fcm.googleapis.com/id", "https://127.0.0.1/id", "https://web.push.apple.com@localhost/id", "https://fcm.googleapis.com:8443/id", "https://fcm.googleapis.com.example.org/id"} {
		s.Endpoint = endpoint
		if valid(s) {
			t.Fatal(endpoint)
		}
	}
	s.Endpoint = "https://web.push.apple.com/id"
	p.client = transport(func(r *http.Request) (*http.Response, error) {
		b, err := io.ReadAll(r.Body)
		if err != nil || len(b) == 0 || bytes.Contains(b, []byte("lembrete")) || r.Header.Get("Content-Encoding") != "aes128gcm" || r.Header.Get("TTL") != "60" || !strings.Contains(r.Header.Get("Authorization"), "k="+public) {
			t.Fatal("requisição inválida")
		}
		return &http.Response{StatusCode: 201, Body: http.NoBody}, nil
	})
	if p.Send(t.Context(), Delivery{Kind: "lembrete", ID: "teste", Subscription: s, TTL: 60}) != 201 {
		t.Fatal("envio")
	}
	s.Keys.P256dh = "inválida"
	if valid(s) {
		t.Fatal("chave inválida")
	}
}
