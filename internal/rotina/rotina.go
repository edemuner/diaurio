// Package rotina mantém o histórico de atividades da família.
package rotina

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/validacao"
)

type Service struct{ DB *sql.DB }

type Request struct {
	Group string `json:"familia"`
	Key   string `json:"chave"`
	Kind  string `json:"tipo"`
	Notes string `json:"notas"`
	Dogs  []Item `json:"caes"`
}

type Item struct {
	Dog     string `json:"cao"`
	Grams   *int   `json:"gramas,omitempty"`
	Confirm string `json:"confirmar,omitempty"`
}

type Repeat struct{ Recent []Activity }

func (*Repeat) Error() string {
	return "Há refeições registradas nos últimos 30 minutos. Confira antes de registrar outra refeição."
}

var uuid = regexp.MustCompile("^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$")

func (r Request) validate() error {
	if r.Kind != "refeicao" && r.Kind != "passeio" {
		return validacao.New("tipo", "tipo_invalido", "Escolha refeição ou passeio.")
	}
	if len(r.Notes) > 4000 || strings.ContainsRune(r.Notes, 0) {
		return validacao.New("notas", "texto_invalido", "Use texto válido com até 4.000 bytes.")
	}
	if len(r.Dogs) == 0 {
		return validacao.New("caes", "selecao_vazia", "Selecione pelo menos um cão.")
	}
	seen := map[string]bool{}
	for i, d := range r.Dogs {
		if !uuid.MatchString(d.Dog) {
			return familia.Unavailable
		}
		if seen[d.Dog] {
			return validacao.New("caes", "cao_repetido", "Selecione cada cão uma única vez.")
		}
		seen[d.Dog] = true
		if r.Kind == "passeio" {
			if d.Grams != nil || d.Confirm != "" {
				return validacao.New("caes", "passeio_invalido", "Retire os dados da refeição.")
			}
			continue
		}
		if d.Grams == nil || *d.Grams <= 0 || *d.Grams > 2147483647 {
			return validacao.New(fmt.Sprintf("gramas_%d", i), "porcao_invalida", "Informe a porção em gramas inteiras, acima de zero.")
		}
		if d.Confirm != "" && !uuid.MatchString(d.Confirm) {
			return validacao.New("caes", "confirmacao_invalida", "Confira a última refeição.")
		}
	}
	return nil
}

func (s Service) Register(ctx context.Context, user string, r Request) (familia.Result, error) {
	var result familia.Result
	if err := r.validate(); err != nil {
		return result, err
	}
	return (familia.Service{DB: s.DB}).Execute(ctx, user, r.Group, r.Key, r, func(tx *sql.Tx, zone, operation string) error {
		// Bloqueie em ordem estável mesmo quando os dois celulares selecionam em ordens diferentes.
		items := append([]Item(nil), r.Dogs...)
		sort.Slice(items, func(i, j int) bool { return items[i].Dog < items[j].Dog })
		for _, d := range items {
			var id string
			err := tx.QueryRowContext(ctx, `SELECT id FROM app.caes WHERE familia_id=$1 AND id=$2 FOR UPDATE`, r.Group, d.Dog).Scan(&id)
			if err == sql.ErrNoRows {
				return familia.Unavailable
			}
			if err != nil {
				return err
			}
		}
		now := time.Now().UTC()
		if r.Kind == "refeicao" {
			if err := checkMeals(ctx, tx, r.Group, zone, items, now); err != nil {
				return err
			}
		}
		for _, d := range items {
			_, err := tx.ExecContext(ctx, `INSERT INTO app.atividades(familia_id,operacao_id,cao_id,tipo,instante,gramas,notas)
 VALUES($1,$2,$3,$4,$5,$6,$7)`, r.Group, operation, d.Dog, r.Kind, now, d.Grams, r.Notes)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func checkMeals(ctx context.Context, tx *sql.Tx, group, zone string, items []Item, now time.Time) error {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return err
	}
	var warning Repeat
	review := false
	for _, d := range items {
		row := tx.QueryRowContext(ctx, activitySQL+`
 WHERE a.familia_id=$1 AND a.cao_id=$2 AND a.tipo='refeicao' AND a.instante >= $3
 ORDER BY a.instante DESC,a.ordem DESC LIMIT 1`, group, d.Dog, now.Add(-30*time.Minute))
		last, err := scanActivity(row, loc)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			return err
		}
		warning.Recent = append(warning.Recent, last)
		if last.ID != d.Confirm {
			review = true
		}
	}
	if review {
		return &warning
	}
	return nil
}

// Complete registra uma única conclusão no histórico do cão.
func Complete(ctx context.Context, tx *sql.Tx, group, operation, dog, occurrence, title string, now time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO app.atividades(familia_id,operacao_id,cao_id,tipo,instante,notas,ocorrencia_id)
 VALUES($1,$2,$3,'tarefa',$4,$5,$6)`, group, operation, dog, now, title, occurrence)
	return err
}

// Administer preserva a dose da ocorrência no momento do registro.
func Administer(ctx context.Context, tx *sql.Tx, group, operation, dog, occurrence, medicine, dose, unit, notes string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO app.atividades(familia_id,operacao_id,cao_id,tipo,instante,ocorrencia_id,medicamento,dose,unidade,notas)
 VALUES($1,$2,$3,'medicamento',clock_timestamp(),$4,$5,$6,$7,$8)`, group, operation, dog, occurrence, medicine, dose, unit, notes)
	return err
}
