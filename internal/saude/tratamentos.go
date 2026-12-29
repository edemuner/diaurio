// Package saude coordena tratamentos e a revisão de uma dose por vez.
package saude

import (
	"context"
	"database/sql"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/edemuner/diaurio/internal/agenda"
	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/rotina"
	"github.com/edemuner/diaurio/internal/validacao"
)

type Service struct{ DB *sql.DB }

type Treatment struct {
	agenda.Task
	Dose string `json:"dose"`
	Unit string `json:"unidade"`
}

var decimal = regexp.MustCompile(`^[0-9]{1,9}([.,][0-9]{1,6})?$`)

func (t Treatment) validate() error {
	if !decimal.MatchString(t.Dose) || strings.Trim(t.Dose, "0.,") == "" {
		return validacao.New("dose", "dose_invalida", "Informe uma dose maior que zero, com até 9 dígitos inteiros e 6 decimais.")
	}
	if strings.TrimSpace(t.Unit) == "" || utf8.RuneCountInString(t.Unit) > 32 || strings.ContainsAny(t.Unit, "\x00\r\n") {
		return validacao.New("unidade", "unidade_invalida", "Informe a unidade com até 32 caracteres.")
	}
	return nil
}

func (s Service) Create(ctx context.Context, user string, t Treatment) (familia.Result, error) {
	return (familia.Service{DB: s.DB}).Execute(ctx, user, t.Group, t.Key, t, func(tx *sql.Tx, zone, op string) error {
		if err := t.validate(); err != nil {
			return err
		}
		if err := t.Schedule(ctx, tx, zone, op); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `WITH med AS (
 INSERT INTO app.medicamentos(familia_id,nome) VALUES($1,$2)
 ON CONFLICT (familia_id,nome) DO UPDATE SET nome=excluded.nome RETURNING id)
 INSERT INTO app.tratamentos(familia_id,cao_id,tarefa_id,medicamento_id,dose,unidade)
 SELECT t.familia_id,t.cao_id,t.id,med.id,$4,$5 FROM app.tarefas t CROSS JOIN med WHERE t.operacao_id=$3`,
			t.Group, strings.TrimSpace(t.Title), op, strings.Replace(t.Dose, ",", ".", 1), strings.TrimSpace(t.Unit))
		return err
	})
}

type Review struct {
	Current agenda.Occurrence `json:"atual"`
	Dog     string            `json:"nome_cao"`
	Last    *rotina.Activity  `json:"ultima,omitempty"`
}

func (s Service) Review(ctx context.Context, user, id string) (Review, error) {
	var r Review
	var zone string
	err := s.DB.QueryRowContext(ctx, `SELECT c.nome,f.fuso FROM app.ocorrencias o
 JOIN app.familias f ON f.id=o.familia_id JOIN app.caes c ON c.id=o.cao_id
 JOIN app.membros m ON m.familia_id=f.id AND m.ativo AND m.usuario_id=$1
 JOIN app.tratamentos tr ON tr.tarefa_id=o.tarefa_id WHERE o.id::text=$2`, user, id).Scan(&r.Dog, &zone)
	if err == sql.ErrNoRows {
		return r, familia.Unavailable
	}
	if err != nil {
		return r, err
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return r, err
	}
	r.Current, err = (agenda.Service{DB: s.DB}).Get(ctx, user, id, time.Now().In(loc))
	if err != nil {
		return Review{}, err
	}
	r.Last, err = (rotina.Service{DB: s.DB}).LastDose(ctx, user, r.Current.Dog, r.Current.Title, loc)
	return r, err
}

type Action struct {
	Group   string `json:"familia"`
	Key     string `json:"chave"`
	ID      string `json:"ocorrencia"`
	Version int    `json:"versao"`
	Kind    string `json:"acao"`
	Notes   string `json:"notas"`
}

func (s Service) Change(ctx context.Context, user string, a Action) (familia.Result, error) {
	return (familia.Service{DB: s.DB}).Execute(ctx, user, a.Group, a.Key, a, func(tx *sql.Tx, zone, op string) error {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			return err
		}
		o, err := agenda.Lock(ctx, tx, user, a.Group, a.ID, a.Version, time.Now().In(loc))
		if err != nil {
			return err
		}
		if o.Dose == "" {
			return familia.Unavailable
		}
		if len(a.Notes) > 4000 || strings.ContainsRune(a.Notes, 0) || a.Kind != "confirmar" && a.Notes != "" {
			return validacao.New("notas", "notas_invalidas", "Use até 4.000 bytes de notas somente na confirmação.")
		}
		switch a.Kind {
		case "assumir":
			if o.Claimant != "" {
				return &agenda.Conflict{Current: o}
			}
			_, err = tx.ExecContext(ctx, `UPDATE app.ocorrencias SET assumida_por=$2,versao=versao+1 WHERE id=$1`, o.ID, user)
		case "liberar", "confirmar":
			if !o.Mine {
				return &agenda.Conflict{Current: o}
			}
			if a.Kind == "confirmar" {
				if err := rotina.Administer(ctx, tx, a.Group, op, o.Dog, o.ID, o.Title, o.Dose, o.Unit, a.Notes); err != nil {
					return err
				}
			}
			_, err = tx.ExecContext(ctx, `UPDATE app.ocorrencias SET assumida_por=NULL,versao=versao+1 WHERE id=$1`, o.ID)
		default:
			return validacao.New("acao", "acao_invalida", "Escolha assumir, liberar ou confirmar a dose.")
		}
		return err
	})
}
