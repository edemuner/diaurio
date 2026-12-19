// Package rotina mantém o histórico de atividades da família.
package rotina

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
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

type Result struct {
	ID string `json:"operacao"`
}

type Repeat struct{ Recent []Activity }

func (*Repeat) Error() string {
	return "Há refeições registradas nos últimos 30 minutos. Confira antes de registrar outra refeição."
}

var Conflict = errors.New("Esta chave já foi usada com outros dados. Confira o histórico antes de registrar novamente.")
var keyPattern = regexp.MustCompile("^[a-f0-9]{32}$")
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

func (s Service) Register(ctx context.Context, user string, r Request) (Result, error) {
	var result Result
	if err := r.validate(); err != nil {
		return result, err
	}
	return s.Execute(ctx, user, r.Group, r.Key, r, func(tx *sql.Tx, zone, operation string) error {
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

// Execute autoriza a escrita e coordena a chave de reenvio dos domínios da família.
// A função só roda no primeiro envio e participa da mesma transação.
func (s Service) Execute(ctx context.Context, user, group, key string, request any, write func(tx *sql.Tx, zone, operation string) error) (Result, error) {
	var result Result
	if !keyPattern.MatchString(key) {
		return result, validacao.New("chave", "chave_invalida", "Chave de reenvio inválida. Abra o formulário novamente.")
	}
	if !uuid.MatchString(group) {
		return result, familia.Unavailable
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	var zone string
	err = tx.QueryRowContext(ctx, `SELECT f.fuso FROM app.membros m JOIN app.familias f ON f.id=m.familia_id
 WHERE m.familia_id=$1 AND m.usuario_id=$2 AND m.ativo FOR SHARE OF m`, group, user).Scan(&zone)
	if err == sql.ErrNoRows {
		return result, familia.Unavailable
	}
	if err != nil {
		return result, err
	}

	// A unicidade espera o primeiro envio. Uma repetição já gravada dispensa novo alerta.
	body, err := json.Marshal(request)
	if err != nil {
		return result, err
	}
	hash := sha256.Sum256(body)
	err = tx.QueryRowContext(ctx, `INSERT INTO app.operacoes(familia_id,autor,chave,pedido_hash)
 VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING RETURNING id`, group, user, key, hash[:]).Scan(&result.ID)
	if err == sql.ErrNoRows {
		err = tx.QueryRowContext(ctx, `SELECT id FROM app.operacoes WHERE familia_id=$1 AND autor=$2 AND chave=$3 AND pedido_hash=$4`, group, user, key, hash[:]).Scan(&result.ID)
		if err == sql.ErrNoRows {
			return Result{}, Conflict
		}
		return result, err
	}
	if err != nil {
		return Result{}, err
	}

	if err := write(tx, zone, result.ID); err != nil {
		return Result{}, err
	}
	return result, tx.Commit()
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
