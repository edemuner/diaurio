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
	TaskID   string     `json:"tarefa"`
	CanClose bool       `json:"pode_encerrar"`
	Dose     string     `json:"dose,omitempty"`
	Unit     string     `json:"unidade,omitempty"`
	End      string     `json:"fim,omitempty"`
	Zone     string     `json:"fuso_original"`
	Claimant string     `json:"assumida_por,omitempty"`
	Mine     bool       `json:"minha,omitempty"`
	Delayed  bool       `json:"adiado,omitempty"`
	ID       string     `json:"id"`
	Dog      string     `json:"cao"`
	Title    string     `json:"titulo"`
	Owner    string     `json:"responsavel,omitempty"`
	Repeat   string     `json:"repeticao"`
	Hours    int        `json:"horas,omitempty"`
	Due      time.Time  `json:"prevista"`
	Alert    time.Time  `json:"aviso"`
	ClosedAt *time.Time `json:"encerrada_em,omitempty"`
	Version  int        `json:"versao"`
	Status   string     `json:"estado"`
	Done     *time.Time `json:"conclusao,omitempty"`
	Author   string     `json:"autor,omitempty"`
}

type Action struct {
	Group   string `json:"familia"`
	Key     string `json:"chave"`
	ID      string `json:"ocorrencia"`
	Version int    `json:"versao"`
	Kind    string `json:"acao"`
	Alert   string `json:"aviso"`
	Zone    string `json:"fuso_anterior,omitempty"`
}

type Conflict struct{ Current Occurrence }

func (c *Conflict) Error() string {
	switch {
	case c.Current.Done != nil:
		return "A conclusão desta ocorrência já foi registrada. Confira o histórico antes de continuar."
	case c.Current.Claimant != "":
		return "Esta dose já foi assumida. Confira a reserva em Hoje antes de continuar."
	default:
		return "O estado desta ocorrência não corresponde ao envio. Atualize Hoje antes de continuar."
	}
}

const occurrenceSQL = `SELECT o.id,o.cao_id,coalesce(med.nome,t.titulo),coalesce(r.nome,''),t.repeticao,t.horas,o.prevista,o.aviso,o.versao,a.instante,coalesce(u.nome,''),
 coalesce(tr.dose::text,''),coalesce(tr.unidade,''),coalesce(to_char(t.fim,'YYYY-MM-DD'),''),
 coalesce(d.nome,''),coalesce(o.assumida_por=$1,false),o.adiamento_id IS NOT NULL,t.fuso,t.encerrada_em,t.id,
 t.encerrada_em IS NULL AND t.repeticao<>'unica' AND (m.administrador OR cadastro.autor=$1)
 FROM app.ocorrencias o JOIN app.tarefas t ON t.id=o.tarefa_id
 JOIN app.membros m ON m.familia_id=o.familia_id AND m.ativo AND m.usuario_id=$1
 JOIN app.operacoes cadastro ON cadastro.id=t.operacao_id
 LEFT JOIN app.tratamentos tr ON tr.tarefa_id=t.id
 LEFT JOIN app.medicamentos med ON med.id=tr.medicamento_id
 LEFT JOIN app.usuarios d ON d.id=o.assumida_por
 LEFT JOIN app.usuarios r ON r.id=t.responsavel
 LEFT JOIN app.atividades a ON a.ocorrencia_id=o.id
 LEFT JOIN app.operacoes p ON p.id=a.operacao_id
 LEFT JOIN app.usuarios u ON u.id=p.autor`

func scan(row interface{ Scan(...any) error }, now time.Time) (Occurrence, error) {
	var o Occurrence
	err := row.Scan(&o.ID, &o.Dog, &o.Title, &o.Owner, &o.Repeat, &o.Hours, &o.Due, &o.Alert, &o.Version,
		&o.Done, &o.Author, &o.Dose, &o.Unit, &o.End, &o.Claimant, &o.Mine, &o.Delayed, &o.Zone, &o.ClosedAt, &o.TaskID, &o.CanClose)
	if err != nil {
		return o, err
	}
	loc := now.Location()
	if o.ClosedAt != nil {
		if o.Done == nil && !o.Due.Before(*o.ClosedAt) {
			return Occurrence{}, AlreadyClosed
		}
		*o.ClosedAt = o.ClosedAt.In(loc)
		// O encerramento é único. Contá-lo na versão invalida formulários
		// abertos sem precisar regravar todas as ocorrências da série.
		o.Version++
	}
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
 WHERE o.familia_id=$2 AND ((a.instante >= $3 AND a.instante < $4)
 OR (a.id IS NULL AND (t.encerrada_em IS NULL OR o.prevista < t.encerrada_em)
 AND (o.prevista < $4 OR o.assumida_por IS NOT NULL OR o.id IN (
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

// Get exige vínculo ativo também na leitura individual.
func (s Service) Get(ctx context.Context, user, id string, now time.Time) (Occurrence, error) {
	o, err := scan(s.DB.QueryRowContext(ctx, occurrenceSQL+`
 WHERE o.id::text=$2`, user, id), now)
	if err == sql.ErrNoRows {
		return o, familia.Unavailable
	}
	return o, err
}

// Lock deve ser chamada dentro de Execute, após a autorização da família.
// A segunda consulta vê a atividade confirmada durante a espera pelo bloqueio.
func Lock(ctx context.Context, tx *sql.Tx, user, group, id string, version int, now time.Time) (Occurrence, error) {
	var locked string
	err := tx.QueryRowContext(ctx, `SELECT id FROM app.ocorrencias WHERE familia_id=$1 AND id::text=$2 FOR UPDATE`, group, id).Scan(&locked)
	if err == sql.ErrNoRows {
		return Occurrence{}, familia.Unavailable
	}
	if err != nil {
		return Occurrence{}, err
	}
	o, err := scan(tx.QueryRowContext(ctx, occurrenceSQL+" WHERE o.id=$2", user, locked), now)
	if err == nil && (o.Done != nil || version != o.Version) {
		return o, &Conflict{Current: o}
	}
	return o, err
}

func (s Service) Change(ctx context.Context, user string, a Action) (familia.Result, error) {
	return (familia.Service{DB: s.DB}).Execute(ctx, user, a.Group, a.Key, a, func(tx *sql.Tx, zone, op string) error {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			return err
		}
		now := time.Now().In(loc)
		o, err := Lock(ctx, tx, user, a.Group, a.ID, a.Version, now)
		if err != nil {
			return err
		}
		switch a.Kind {
		case "adiar":
			if o.ClosedAt != nil {
				return AlreadyClosed
			}
			if a.Zone != "" && a.Zone != zone {
				return familia.ZoneChanged
			}
			alert, err := time.ParseInLocation(localMinute, a.Alert, loc)
			if err != nil || alert.Format(localMinute) != a.Alert || !alert.After(now) || !alert.After(o.Alert) {
				return validacao.New("aviso", "aviso_invalido", "Escolha um horário futuro após o aviso atual, no fuso da família.")
			}
			_, err = tx.ExecContext(ctx, `UPDATE app.ocorrencias SET aviso=$2,adiamento_id=$3,versao=versao+1 WHERE id=$1`, o.ID, alert, op)
			return err
		case "concluir":
			if o.Dose != "" {
				return validacao.New("acao", "revisao_obrigatoria", "Abra a dose e confira quem assumiu antes de confirmar.")
			}
			if a.Alert != "" {
				return validacao.New("aviso", "aviso_inesperado", "Retire o aviso ao concluir.")
			}
			return rotina.Complete(ctx, tx, a.Group, op, o.Dog, o.ID, o.Title, now)
		default:
			return validacao.New("acao", "acao_invalida", "Escolha adiar ou concluir.")
		}
	})
}
