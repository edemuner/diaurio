// Package despesas registra compras da família e divide o valor entre os cães.
package despesas

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/rotina"
	"github.com/edemuner/diaurio/internal/validacao"
)

type Service struct{ DB *sql.DB }

type Request struct {
	Group    string   `json:"familia"`
	Key      string   `json:"chave"`
	Value    string   `json:"valor"`
	Date     string   `json:"data"`
	Category string   `json:"categoria"`
	Payer    string   `json:"pagador"`
	Dogs     []string `json:"caes"`
}

var money = regexp.MustCompile(`^([0-9]{1,9})(?:[.,]([0-9]{1,2}))?$`)
var uuid = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$`)

func cents(value string) int64 {
	parts := money.FindStringSubmatch(value)
	if parts == nil {
		return 0
	}
	n, _ := strconv.ParseInt(parts[1]+(parts[2] + "00")[:2], 10, 64)
	return n
}

func (r Request) validate(now time.Time, total int64) error {
	if total == 0 {
		return validacao.New("valor", "valor_invalido", "Informe um valor positivo com até 9 dígitos inteiros e 2 casas decimais, sem separar milhares.")
	}
	day, err := time.Parse(time.DateOnly, r.Date)
	if err != nil || day.Year() == 0 || r.Date > now.Format(time.DateOnly) {
		return validacao.New("data", "data_invalida", "Informe uma data válida até hoje no fuso da família.")
	}
	switch r.Category {
	case "Ração", "Petiscos", "Medicamentos", "Consultas veterinárias", "Vacinas", "Exames", "Banhos e tosas", "Brinquedos", "Acessórios", "Outros":
	default:
		return validacao.New("categoria", "categoria_invalida", "Escolha uma categoria da lista.")
	}
	if !uuid.MatchString(r.Payer) {
		return validacao.New("pagador", "pagador_invalido", "Escolha quem pagou.")
	}
	if len(r.Dogs) == 0 {
		return validacao.New("caes", "selecao_vazia", "Selecione pelo menos um cão.")
	}
	for i, dog := range r.Dogs {
		if !uuid.MatchString(dog) {
			return familia.Unavailable
		}
		if i > 0 && dog == r.Dogs[i-1] {
			return validacao.New("caes", "cao_repetido", "Selecione cada cão uma única vez.")
		}
	}
	return nil
}

func split(total int64, count int) []int64 {
	amounts := make([]int64, count)
	for i := range amounts {
		amounts[i] = total / int64(count)
		if int64(i) < total%int64(count) {
			amounts[i]++
		}
	}
	return amounts
}

func (s Service) Register(ctx context.Context, user string, r Request) (rotina.Result, error) {
	// A mesma ordem define tanto a chave de comparação do pedido quanto os centavos extras.
	r.Dogs = slices.Clone(r.Dogs)
	slices.Sort(r.Dogs)
	return (rotina.Service{DB: s.DB}).Execute(ctx, user, r.Group, r.Key, r, func(tx *sql.Tx, zone, op string) error {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			return err
		}
		total := cents(r.Value)
		if err := r.validate(time.Now().In(loc), total); err != nil {
			return err
		}
		var payer string
		err = tx.QueryRowContext(ctx, `SELECT usuario_id FROM app.membros
 WHERE familia_id=$1 AND usuario_id=$2 AND ativo FOR SHARE`, r.Group, r.Payer).Scan(&payer)
		if err == sql.ErrNoRows {
			return familia.Unavailable
		}
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO app.despesas(familia_id,operacao_id,data,categoria,pagador,centavos)
 VALUES($1,$2,$3,$4,$5,$6)`, r.Group, op, r.Date, r.Category, payer, total)
		if err != nil {
			return err
		}
		var count int
		var sum int64
		err = tx.QueryRowContext(ctx, `WITH inseridos AS (
 INSERT INTO app.rateios(familia_id,operacao_id,cao_id,centavos)
 SELECT c.familia_id,$2,c.id,r.centavos
 FROM unnest($3::text[], $4::bigint[]) AS r(cao,centavos)
 JOIN app.caes c ON c.id=r.cao::uuid AND c.familia_id=$1
 RETURNING centavos)
 SELECT count(*),coalesce(sum(centavos),0) FROM inseridos`, r.Group, op, r.Dogs, split(total, len(r.Dogs))).Scan(&count, &sum)
		if err != nil {
			return err
		}
		if count != len(r.Dogs) {
			return familia.Unavailable
		}
		if sum != total {
			return errors.New("soma do rateio divergente")
		}
		return nil
	})
}
