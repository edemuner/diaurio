package rotina

import (
	"context"
	"database/sql"
	"time"

	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/validacao"
)

type Activity struct {
	Medicine string     `json:"medicamento,omitempty"`
	Dose     string     `json:"dose,omitempty"`
	Unit     string     `json:"unidade,omitempty"`
	Due      *time.Time `json:"prevista,omitempty"`
	ID       string     `json:"id"`
	Dog      string     `json:"cao"`
	Kind     string     `json:"tipo"`
	At       time.Time  `json:"instante"`
	Author   string     `json:"autor"`
	Grams    *int       `json:"gramas,omitempty"`
	Notes    string     `json:"notas,omitempty"`
}

type Page struct {
	Activities []Activity `json:"atividades"`
	Next       string     `json:"antes,omitempty"`
}

const columns = `a.id,a.cao_id,a.tipo,a.instante,u.nome,a.gramas,a.notas,oc.prevista,
 coalesce(a.medicamento,''),coalesce(a.dose::text,''),coalesce(a.unidade,'')`

const activitySQL = `SELECT ` + columns + `
 FROM app.atividades a LEFT JOIN app.ocorrencias oc ON oc.id=a.ocorrencia_id
 JOIN app.operacoes o ON o.id=a.operacao_id
 JOIN app.usuarios u ON u.id=o.autor`

func scanActivity(row interface{ Scan(...any) error }, loc *time.Location) (Activity, error) {
	var a Activity
	err := row.Scan(&a.ID, &a.Dog, &a.Kind, &a.At, &a.Author, &a.Grams, &a.Notes, &a.Due, &a.Medicine, &a.Dose, &a.Unit)
	if a.Due != nil {
		*a.Due = a.Due.In(loc)
	}
	a.At = a.At.In(loc)
	return a, err
}

func readActivities(rows *sql.Rows, loc *time.Location) ([]Activity, error) {
	defer rows.Close()
	list := []Activity{}
	for rows.Next() {
		a, err := scanActivity(rows, loc)
		if err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (s Service) Latest(ctx context.Context, user, group, zone string) (map[string][]Activity, error) {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT `+columns+`
 FROM app.caes c JOIN app.membros m USING(familia_id)
 CROSS JOIN (VALUES ('refeicao'),('passeio'),('medicamento')) AS tipos(tipo)
 CROSS JOIN LATERAL (SELECT * FROM app.atividades
 WHERE familia_id=c.familia_id AND cao_id=c.id AND tipo=tipos.tipo
 ORDER BY instante DESC,ordem DESC LIMIT 1) a LEFT JOIN app.ocorrencias oc ON oc.id=a.ocorrencia_id
 JOIN app.operacoes o ON o.id=a.operacao_id JOIN app.usuarios u ON u.id=o.autor
 WHERE m.ativo AND m.usuario_id=$1 AND c.familia_id=$2`, user, group)
	if err != nil {
		return nil, err
	}
	list, err := readActivities(rows, loc)
	if err != nil {
		return nil, err
	}
	byDog := map[string][]Activity{}
	for _, a := range list {
		byDog[a.Dog] = append(byDog[a.Dog], a)
	}
	return byDog, nil
}

func (s Service) History(ctx context.Context, user, dog, before string) (Page, error) {
	const size = 20
	var p Page
	if !uuid.MatchString(dog) {
		return p, familia.Unavailable
	}
	if before != "" && !uuid.MatchString(before) {
		return p, validacao.New("antes", "cursor_invalido", "Abra o histórico novamente.")
	}
	var group, zone string
	err := s.DB.QueryRowContext(ctx, `SELECT f.id,f.fuso FROM app.caes c JOIN app.membros m USING(familia_id)
 JOIN app.familias f ON f.id=c.familia_id
 WHERE m.ativo AND m.usuario_id=$1 AND c.id=$2`, user, dog).Scan(&group, &zone)
	if err == sql.ErrNoRows {
		return p, familia.Unavailable
	}
	if err != nil {
		return p, err
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return p, err
	}
	rows, err := s.DB.QueryContext(ctx, activitySQL+`
 JOIN app.membros m ON m.familia_id=a.familia_id AND m.ativo AND m.usuario_id=$1
 WHERE a.familia_id=$2 AND a.cao_id=$3 AND ($4::text='' OR (a.instante,a.ordem) <
 (SELECT instante,ordem FROM app.atividades WHERE familia_id=$2 AND cao_id=$3 AND id=NULLIF($4,'')::uuid))
 ORDER BY a.instante DESC,a.ordem DESC LIMIT $5`, user, group, dog, before, size+1)
	if err != nil {
		return p, err
	}
	p.Activities, err = readActivities(rows, loc)
	if len(p.Activities) > size {
		p.Activities = p.Activities[:size]
		p.Next = p.Activities[size-1].ID
	}
	return p, err
}

// LastDose procura o mesmo medicamento no histórico do cão, inclusive em tratamentos anteriores.
func (s Service) LastDose(ctx context.Context, user, dog, medicine string, loc *time.Location) (*Activity, error) {
	a, err := scanActivity(s.DB.QueryRowContext(ctx, activitySQL+`
 JOIN app.membros m ON m.familia_id=a.familia_id AND m.ativo AND m.usuario_id=$1
 WHERE a.cao_id=$2 AND a.tipo='medicamento' AND a.medicamento=$3
 ORDER BY a.instante DESC,a.ordem DESC LIMIT 1`, user, dog, medicine), loc)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &a, err
}
