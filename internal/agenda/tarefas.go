// Package agenda mantém os horários previstos e os avisos de cada tarefa.
package agenda

import (
	"context"
	"database/sql"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/validacao"
)

type Service struct {
	DB *sql.DB
	// Clock permite simular o instante de corte após obter os bloqueios.
	Clock func() time.Time
}

type Task struct {
	Group  string `json:"familia"`
	Key    string `json:"chave"`
	Dog    string `json:"cao"`
	Owner  string `json:"responsavel"`
	Title  string `json:"titulo"`
	Start  string `json:"inicio"`
	Repeat string `json:"repeticao"`
	Hours  int    `json:"horas"`
	End    string `json:"fim"`
	Lead   int    `json:"antecedencia"`
	Zone   string `json:"fuso_anterior,omitempty"`
}

const localMinute = "2006-01-02T15:04"
const horizon = 8 * 24 * time.Hour

func (t Task) validate(now time.Time) (time.Time, error) {
	start, err := time.ParseInLocation(localMinute, t.Start, now.Location())
	if strings.TrimSpace(t.Title) == "" || strings.ContainsRune(t.Title, 0) || utf8.RuneCountInString(t.Title) > 120 {
		return start, validacao.New("titulo", "titulo_invalido", "Informe uma tarefa com até 120 caracteres.")
	}
	if err != nil || start.Format(localMinute) != t.Start || start.Year() > 9998 || start.Before(now.AddDate(0, 0, -366)) {
		return start, validacao.New("inicio", "inicio_invalido", "Use uma data e hora válidas no fuso da família, até 366 dias no passado.")
	}
	switch t.Repeat {
	case "unica", "diaria", "semanal":
		if t.Hours != 0 {
			return start, validacao.New("repeticao", "intervalo_inesperado", "Use horas apenas na repetição por intervalo.")
		}
	case "intervalo":
		if t.Hours < 1 || t.Hours > 8760 {
			return start, validacao.New("horas", "intervalo_invalido", "Informe de 1 a 8.760 horas inteiras.")
		}
	default:
		return start, validacao.New("repeticao", "repeticao_invalida", "Escolha como repetir a tarefa.")
	}
	if t.End != "" {
		_, err := time.Parse(time.DateOnly, t.End)
		if err != nil || t.End < t.Start[:10] || t.Repeat == "unica" {
			return start, validacao.New("fim", "fim_invalido", "Para repetições, use uma data igual ou posterior ao início.")
		}
	}
	if t.Lead < 0 || t.Lead > 10080 {
		return start, validacao.New("antecedencia", "antecedencia_invalida", "Informe de 0 a 10.080 minutos inteiros.")
	}
	return start, nil
}

func (s Service) Create(ctx context.Context, user string, t Task) (familia.Result, error) {
	return (familia.Service{DB: s.DB}).Execute(ctx, user, t.Group, t.Key, t, func(tx *sql.Tx, zone, op string) error {
		return t.Schedule(ctx, tx, zone, op)
	})
}

// Schedule cria a tarefa e os horários na transação de cadastro.
func (t Task) Schedule(ctx context.Context, tx *sql.Tx, zone, op string) error {
	// O formulário pode ter ficado aberto durante uma troca de fuso.
	if t.Zone != "" && t.Zone != zone {
		return familia.ZoneChanged
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return err
	}
	now := time.Now().In(loc)
	start, err := t.validate(now)
	if err != nil {
		return err
	}
	if t.Owner != "" {
		var member string
		err = tx.QueryRowContext(ctx, `SELECT usuario_id FROM app.membros WHERE familia_id=$1 AND usuario_id::text=$2 AND ativo FOR SHARE`, t.Group, t.Owner).Scan(&member)
		if err == sql.ErrNoRows {
			return familia.Unavailable
		}
		if err != nil {
			return err
		}
	}
	var id string
	err = tx.QueryRowContext(ctx, `INSERT INTO app.tarefas(familia_id,operacao_id,cao_id,responsavel,titulo,fuso,inicio,repeticao,horas,fim,antecedencia,proxima)
 SELECT familia_id,$2,id,NULLIF($4,'')::uuid,$5,$6,$7,$8,$9,NULLIF($10,'')::date,$11,$7 FROM app.caes
 WHERE familia_id=$1 AND id::text=$3 RETURNING id`, t.Group, op, t.Dog, t.Owner, strings.TrimSpace(t.Title), zone, start, t.Repeat, t.Hours, t.End, t.Lead).Scan(&id)
	if err == sql.ErrNoRows {
		return familia.Unavailable
	}
	if err != nil {
		return err
	}
	until := now.Add(horizon)
	// Mesmo uma tarefa distante ganha a primeira ocorrência no cadastro.
	if start.After(until) {
		until = start
	}
	return generate(ctx, tx, id, until)
}

// Restaura a hora original a cada data civil, inclusive após uma mudança de fuso.
// Um horário inexistente é pulado. Intervalos contam horas decorridas.
func next(start, current time.Time, repeat string, hours int) time.Time {
	switch repeat {
	case "unica":
		return time.Time{}
	case "intervalo":
		return current.Add(time.Duration(hours) * time.Hour)
	}
	days := 1
	if repeat == "semanal" {
		days = 7
	}
	date := time.Date(current.Year(), current.Month(), current.Day(), 0, 0, 0, 0, time.UTC)
	for {
		date = date.AddDate(0, 0, days)
		at := time.Date(date.Year(), date.Month(), date.Day(), start.Hour(), start.Minute(), 0, 0, start.Location())
		if at.Hour() == start.Hour() && at.Minute() == start.Minute() && at.Day() == date.Day() {
			return at
		}
	}
}

// proxima aponta para o primeiro instante ainda não gerado. Revalidar
// sob bloqueio, pois a série pode ter sido encerrada após a seleção.
func generate(ctx context.Context, tx *sql.Tx, id string, until time.Time) error {
	var start, at time.Time
	var zone, repeat, end string
	var hours, lead int
	err := tx.QueryRowContext(ctx, `SELECT inicio,proxima,fuso,repeticao,horas,coalesce(to_char(fim,'YYYY-MM-DD'),''),antecedencia
 FROM app.tarefas WHERE id=$1 AND encerrada_em IS NULL AND proxima IS NOT NULL FOR UPDATE`, id).Scan(&start, &at, &zone, &repeat, &hours, &end, &lead)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return err
	}
	start, at = start.In(loc), at.In(loc)
	var times []time.Time
	for !at.IsZero() && !at.After(until) {
		times = append(times, at)
		at = next(start, at, repeat, hours)
		if at.Year() > 9999 || end != "" && at.Format(time.DateOnly) > end {
			at = time.Time{}
		}
	}
	if len(times) == 0 {
		return nil
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO app.ocorrencias(familia_id,cao_id,tarefa_id,prevista,aviso)
 SELECT familia_id,cao_id,id,d,d-$3*interval '1 minute'
 FROM app.tarefas CROSS JOIN unnest($2::timestamptz[]) AS d WHERE id=$1
 ON CONFLICT(tarefa_id,prevista) DO NOTHING`, id, times, lead)
	if err != nil {
		return err
	}
	var cursor *time.Time
	if !at.IsZero() {
		cursor = &at
	}
	_, err = tx.ExecContext(ctx, `UPDATE app.tarefas SET proxima=$2 WHERE id=$1`, id, cursor)
	return err
}

func (s Service) Refill(ctx context.Context, now time.Time) error {
	until := now.Add(horizon)
	rows, err := s.DB.QueryContext(ctx, `SELECT id FROM app.tarefas WHERE encerrada_em IS NULL AND proxima <= $1 ORDER BY proxima`, until)
	if err != nil {
		return err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range ids {
		tx, err := s.DB.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if err := generate(ctx, tx, id, until); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}
