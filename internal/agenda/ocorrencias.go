package agenda

import (
	"context"
	"database/sql"
	"time"

	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/rotina"
	"github.com/edemuner/diaurio/internal/validacao"
)

type Occurrence struct {
	ID      string     `json:"id"`
	Dog     string     `json:"cao"`
	Title   string     `json:"titulo"`
	Owner   string     `json:"responsavel,omitempty"`
	Repeat  string     `json:"repeticao"`
	Hours   int        `json:"horas,omitempty"`
	Due     time.Time  `json:"prevista"`
	Alert   time.Time  `json:"aviso"`
	Version int        `json:"versao"`
	Status  string     `json:"estado"`
	Done    *time.Time `json:"conclusao,omitempty"`
	Author  string     `json:"autor,omitempty"`
}

type Action struct {
	Group   string `json:"familia"`
	Key     string `json:"chave"`
	ID      string `json:"ocorrencia"`
	Version int    `json:"versao"`
	Kind    string `json:"acao"`
	Alert   string `json:"aviso"`
}

type Conflict struct{ Current Occurrence }

func (*Conflict) Error() string {
	return "Outro registro alterou esta ocorrência. Atualize Hoje antes de continuar."
}

const occurrenceSQL = `SELECT o.id,o.cao_id,t.titulo,coalesce(r.nome,''),t.repeticao,t.horas,o.prevista,o.aviso,o.versao,a.instante,coalesce(u.nome,'')
 FROM app.ocorrencias o JOIN app.tarefas t ON t.id=o.tarefa_id
 LEFT JOIN app.usuarios r ON r.id=t.responsavel
 LEFT JOIN app.atividades a ON a.ocorrencia_id=o.id
 LEFT JOIN app.operacoes p ON p.id=a.operacao_id
 LEFT JOIN app.usuarios u ON u.id=p.autor`

func scan(row interface{ Scan(...any) error }, now time.Time) (Occurrence, error) {
	var o Occurrence
	err := row.Scan(&o.ID, &o.Dog, &o.Title, &o.Owner, &o.Repeat, &o.Hours, &o.Due, &o.Alert, &o.Version, &o.Done, &o.Author)
	if err != nil {
		return o, err
	}
	loc := now.Location()
	o.Due, o.Alert = o.Due.In(loc), o.Alert.In(loc)
	switch {
	case o.Done != nil:
		*o.Done = o.Done.In(loc)
		o.Status = "concluida"
	case o.Due.Before(now):
		o.Status = "atrasada"
	default:
		o.Status = "pendente"
	}
	return o, nil
}

// Em alguns fusos a mudança de horário elimina a meia-noite. Nesse caso,
// time.Date pode devolver a última hora da véspera.
func dayStart(now time.Time, offset int) time.Time {
	day := time.Date(now.Year(), now.Month(), now.Day()+offset, 0, 0, 0, 0, time.UTC)
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, now.Location())
	if start.Day() != day.Day() {
		_, end := start.ZoneBounds()
		if !end.IsZero() {
			return end
		}
	}
	return start
}

// Inclui pendências anteriores, conclusões do dia e a primeira ocorrência
// pendente após hoje de cada tarefa, mesmo com início distante.
func (s Service) List(ctx context.Context, user, group string, now time.Time) ([]Occurrence, error) {
	today := dayStart(now, 0)
	tomorrow := dayStart(now, 1)
	rows, err := s.DB.QueryContext(ctx, occurrenceSQL+`
 JOIN app.membros m ON m.familia_id=o.familia_id AND m.ativo AND m.usuario_id=$1
 WHERE o.familia_id=$2 AND ((a.instante >= $3 AND a.instante < $4)
 OR (a.id IS NULL AND (o.prevista < $4 OR o.id IN (
 SELECT DISTINCT ON (f.tarefa_id) f.id FROM app.ocorrencias f
 LEFT JOIN app.atividades feita ON feita.ocorrencia_id=f.id
 WHERE f.familia_id=$2 AND f.prevista >= $4 AND feita.id IS NULL
 ORDER BY f.tarefa_id,f.prevista))))
 ORDER BY o.prevista,o.id`, user, group, today, tomorrow)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Occurrence{}
	for rows.Next() {
		o, err := scan(rows, now)
		if err != nil {
			return nil, err
		}
		list = append(list, o)
	}
	return list, rows.Err()
}

func (s Service) Change(ctx context.Context, user string, a Action) (rotina.Result, error) {
	return (rotina.Service{DB: s.DB}).Execute(ctx, user, a.Group, a.Key, a, func(tx *sql.Tx, zone, op string) error {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			return err
		}
		// A consulta seguinte vê também a atividade confirmada enquanto esperávamos o bloqueio.
		var id string
		err = tx.QueryRowContext(ctx, `SELECT id FROM app.ocorrencias WHERE familia_id=$1 AND id::text=$2 FOR UPDATE`, a.Group, a.ID).Scan(&id)
		if err == sql.ErrNoRows {
			return familia.Unavailable
		}
		if err != nil {
			return err
		}
		now := time.Now().In(loc)
		o, err := scan(tx.QueryRowContext(ctx, occurrenceSQL+" WHERE o.id=$1", id), now)
		if err != nil {
			return err
		}
		if o.Done != nil || a.Version != o.Version {
			return &Conflict{Current: o}
		}
		switch a.Kind {
		case "adiar":
			alert, err := time.ParseInLocation(localMinute, a.Alert, loc)
			if err != nil || alert.Format(localMinute) != a.Alert || !alert.After(now) || !alert.After(o.Alert) {
				return validacao.New("aviso", "aviso_invalido", "Escolha um horário futuro após o aviso atual, no fuso da família.")
			}
			_, err = tx.ExecContext(ctx, `UPDATE app.ocorrencias SET aviso=$2,adiamento_id=$3,versao=versao+1 WHERE id=$1`, id, alert, op)
			return err
		case "concluir":
			if a.Alert != "" {
				return validacao.New("aviso", "aviso_inesperado", "Retire o aviso ao concluir.")
			}
			return rotina.Complete(ctx, tx, a.Group, op, o.Dog, id, o.Title, now)
		default:
			return validacao.New("acao", "acao_invalida", "Escolha adiar ou concluir.")
		}
	})
}
