package agenda

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/edemuner/diaurio/internal/familia"
)

type SeriesClosure struct {
	Group string `json:"familia"`
	Key   string `json:"chave"`
	ID    string `json:"tarefa"`
}

var AlreadyClosed = errors.New("Esta série já foi encerrada. Atualize Hoje antes de continuar.")

type ReservedDose struct {
	ID       string    `json:"ocorrencia"`
	Claimant string    `json:"assumida_por"`
	Due      time.Time `json:"prevista"`
}

func (e *ReservedDose) Error() string {
	return "Há uma dose assumida nesta série. Confira a reserva em Hoje antes de encerrar."
}

// CloseSeries ordena o encerramento com as ações da família e com a
// reposição, que bloqueia somente a tarefa. A operação identifica o autor.
func (s Service) CloseSeries(ctx context.Context, user string, c SeriesClosure) (familia.Result, error) {
	var closed bool
	authorize := func(tx *sql.Tx, admin bool) error {
		err := tx.QueryRowContext(ctx, `SELECT t.encerrada_em IS NOT NULL
 FROM app.tarefas t JOIN app.operacoes p ON p.id=t.operacao_id
 WHERE t.familia_id=$1 AND t.id::text=$2 AND t.repeticao<>'unica'
 AND ($3 OR p.autor=$4) FOR UPDATE OF t`, c.Group, c.ID, admin, user).Scan(&closed)
		if err == sql.ErrNoRows {
			return familia.Unavailable
		}
		return err
	}
	return (familia.Service{DB: s.DB}).ExecuteAuthorized(ctx, user, c.Group, c.Key, c, authorize, func(tx *sql.Tx, zone, op string) error {
		if closed {
			return AlreadyClosed
		}
		var dose ReservedDose
		err := tx.QueryRowContext(ctx, `SELECT o.id,u.nome,o.prevista
 FROM app.ocorrencias o JOIN app.usuarios u ON u.id=o.assumida_por
 WHERE o.tarefa_id=$1 ORDER BY o.prevista LIMIT 1`, c.ID).Scan(&dose.ID, &dose.Claimant, &dose.Due)
		if err == nil {
			loc, err := time.LoadLocation(zone)
			if err != nil {
				return err
			}
			dose.Due = dose.Due.In(loc)
			return &dose
		}
		if err != sql.ErrNoRows {
			return err
		}

		// Usar a mesma precisão de timestamptz na geração e na gravação.
		now := s.Clock
		if now == nil {
			now = time.Now
		}
		cut := now().UTC().Truncate(time.Microsecond)
		if err := generate(ctx, tx, c.ID, cut.Add(-time.Microsecond)); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE app.tarefas
 SET proxima=NULL,encerrada_em=$2,encerramento_id=$3 WHERE id=$1`, c.ID, cut, op)
		return err
	})
}
