package web

import (
	"crypto/sha256"
	"database/sql"
	"io"
	"net/http"
	"time"

	"github.com/edemuner/diaurio/internal/familia"
)

// O fluxo só sinaliza mudanças. Não publica identificadores ou dados familiares.
func (a *application) events(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("__Host-diaurio")
	if err != nil {
		a.failure(w, r, familia.Unauthorized)
		return
	}
	hash := sha256.Sum256([]byte(cookie.Value))
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	controller := http.NewResponseController(w)
	previous := ""
	heartbeat := time.Now()
	for {
		var revision string
		err = a.service.DB.QueryRowContext(r.Context(), `SELECT md5(coalesce(string_agg(f.id::text||':'||f.revisao,',' ORDER BY f.id),''))
 FROM app.sessoes s LEFT JOIN app.membros m ON m.usuario_id=s.usuario_id AND m.ativo
 LEFT JOIN app.familias f ON f.id=m.familia_id
 WHERE s.token_hash=$1 AND s.expira>now() GROUP BY s.token_hash`, hash[:]).Scan(&revision)
		if err != nil {
			if previous == "" {
				if err == sql.ErrNoRows {
					err = familia.Unauthorized
				}
				a.failure(w, r, err)
			}
			return
		}
		if previous == "" {
			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("X-Accel-Buffering", "no")
		}
		if previous != revision || time.Now().After(heartbeat) {
			message := ": ativo\n\n"
			if previous != revision {
				message = "data: atualizar\n\n"
			}
			controller.SetWriteDeadline(time.Now().Add(25 * time.Second))
			if _, err = io.WriteString(w, message); err != nil || controller.Flush() != nil {
				return
			}
			previous = revision
			heartbeat = time.Now().Add(12 * time.Second)
		}
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
		}
	}
}
