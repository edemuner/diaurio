package despesas

import (
	"context"
	"database/sql"
	"time"

	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/validacao"
)

type Month struct {
	Total    int64     `json:"total_centavos"`
	Expenses []Expense `json:"despesas"`
}

type Expense struct {
	ID       string  `json:"operacao"`
	Date     string  `json:"data"`
	Category string  `json:"categoria"`
	Payer    string  `json:"pagador"`
	Author   string  `json:"autor"`
	Cents    int64   `json:"centavos"`
	Shares   []Share `json:"rateios"`
}

type Share struct {
	Dog   string `json:"cao"`
	Cents int64  `json:"centavos"`
}

func (s Service) Total(ctx context.Context, user, group string, local time.Time) (int64, error) {
	var total int64
	err := s.DB.QueryRowContext(ctx, `SELECT coalesce(sum(d.centavos),0)
 FROM app.membros m LEFT JOIN app.despesas d ON d.familia_id=m.familia_id
 AND d.data >= $3::date AND d.data < $3::date + interval '1 month'
 WHERE m.ativo AND m.usuario_id=$1 AND m.familia_id=$2 GROUP BY m.familia_id`, user, group, local.Format("2006-01")+"-01").Scan(&total)
	if err == sql.ErrNoRows {
		return 0, familia.Unavailable
	}
	return total, err
}

func (s Service) List(ctx context.Context, user, group, month string) (Month, error) {
	result := Month{Expenses: []Expense{}}
	start, err := time.Parse("2006-01", month)
	if err != nil || start.Year() == 0 {
		return result, validacao.New("mes", "mes_invalido", "Informe o mês no formato AAAA-MM.")
	}
	if !uuid.MatchString(group) {
		return result, familia.Unavailable
	}
	var active bool
	err = s.DB.QueryRowContext(ctx, `SELECT ativo FROM app.membros WHERE usuario_id=$1 AND familia_id=$2`, user, group).Scan(&active)
	if err == sql.ErrNoRows || err == nil && !active {
		return result, familia.Unavailable
	}
	if err != nil {
		return result, err
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT d.operacao_id,to_char(d.data,'YYYY-MM-DD'),d.categoria,
 p.nome,a.nome,d.centavos,r.cao_id,r.centavos
 FROM app.despesas d JOIN app.rateios r USING(familia_id,operacao_id)
 JOIN app.membros m USING(familia_id)
 JOIN app.operacoes o ON o.id=d.operacao_id
 JOIN app.usuarios p ON p.id=d.pagador JOIN app.usuarios a ON a.id=o.autor
 WHERE m.ativo AND m.usuario_id=$1 AND d.familia_id=$2
 AND d.data >= $3::date AND d.data < $3::date + interval '1 month'
 ORDER BY d.data DESC,d.operacao_id,r.cao_id`, user, group, month+"-01")
	if err != nil {
		return result, err
	}
	defer rows.Close()
	var last *Expense
	for rows.Next() {
		var e Expense
		var share Share
		if err := rows.Scan(&e.ID, &e.Date, &e.Category, &e.Payer, &e.Author, &e.Cents, &share.Dog, &share.Cents); err != nil {
			return result, err
		}
		if last == nil || last.ID != e.ID {
			result.Total += e.Cents
			result.Expenses = append(result.Expenses, e)
			last = &result.Expenses[len(result.Expenses)-1]
		}
		last.Shares = append(last.Shares, share)
	}
	return result, rows.Err()
}
