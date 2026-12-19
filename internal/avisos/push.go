// Package avisos entrega avisos genéricos. A consulta dos dados sempre exige sessão.
package avisos

import (
	"context"
	"crypto/ecdh"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/edemuner/diaurio/internal/validacao"
)

type Push struct {
	Public         string
	private, email string
	client         webpush.HTTPClient
}

func Configure(private, email string) (Push, error) {
	if private == "" && email == "" {
		return Push{}, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(private)
	key, e := ecdh.P256().NewPrivateKey(b)
	address, a := mail.ParseAddress(email)
	if err != nil || e != nil || a != nil || address.Address != email {
		return Push{}, errors.New("configuração VAPID inválida")
	}
	return Push{Public: base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()), private: private, email: email,
		client: &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

// A URL vem do cliente. Só aceitamos provedores conhecidos na porta HTTPS padrão.
func valid(s webpush.Subscription) bool {
	u, err := url.Parse(s.Endpoint)
	if err != nil || len(s.Endpoint) > 2048 || u.Scheme != "https" || u.User != nil || u.Fragment != "" || len(u.Path) < 2 {
		return false
	}
	switch u.Host {
	case "fcm.googleapis.com", "updates.push.services.mozilla.com", "web.push.apple.com":
	default:
		if !strings.HasSuffix(u.Host, ".notify.windows.com") {
			return false
		}
	}
	auth, err := base64.RawURLEncoding.DecodeString(s.Keys.Auth)
	if err != nil || len(auth) != 16 {
		return false
	}
	dh, err := base64.RawURLEncoding.DecodeString(s.Keys.P256dh)
	if err != nil {
		return false
	}
	_, err = ecdh.P256().NewPublicKey(dh)
	return err == nil
}

func Subscribed(ctx context.Context, db *sql.DB, token string) (bool, error) {
	h := sha256.Sum256([]byte(token))
	var active bool
	err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM app.assinaturas WHERE sessao=$1)", h[:]).Scan(&active)
	return active, err
}

func Subscribe(ctx context.Context, db *sql.DB, token string, s webpush.Subscription) error {
	if !valid(s) {
		return validacao.New("", "assinatura_invalida", "Assinatura de avisos inválida. Tente ativar os avisos novamente neste navegador.")
	}
	h := sha256.Sum256([]byte(token))
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Reativar no mesmo navegador com outra sessão descarta a fila anterior.
	_, err = tx.ExecContext(ctx, `DELETE FROM app.assinaturas WHERE (endpoint=$1 OR sessao=$2)
 AND (endpoint<>$1 OR sessao<>$2 OR p256dh<>$3 OR auth<>$4)`, s.Endpoint, h[:], s.Keys.P256dh, s.Keys.Auth)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO app.assinaturas(sessao,endpoint,p256dh,auth)
 VALUES($1,$2,$3,$4) ON CONFLICT(sessao) DO NOTHING`, h[:], s.Endpoint, s.Keys.P256dh, s.Keys.Auth)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func Unsubscribe(ctx context.Context, db *sql.DB, token string) error {
	h := sha256.Sum256([]byte(token))
	_, err := db.ExecContext(ctx, "DELETE FROM app.assinaturas WHERE sessao=$1", h[:])
	return err
}

type Delivery struct {
	ID, Kind     string
	Subscription webpush.Subscription
	TTL          int
}

func (p Push) Send(ctx context.Context, d Delivery) int {
	if !valid(d.Subscription) {
		return 400
	}
	response, err := webpush.SendNotificationWithContext(ctx, []byte(d.Kind+" "+d.ID), &d.Subscription, &webpush.Options{
		HTTPClient: p.client, Subscriber: p.email, VAPIDPrivateKey: p.private, VAPIDPublicKey: p.Public, TTL: d.TTL,
	})
	if err != nil {
		return 0
	}
	response.Body.Close()
	return response.StatusCode
}
