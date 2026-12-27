package familia

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"path"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/edemuner/diaurio/internal/validacao"
)

type Member struct {
	ID   string `json:"id"`
	Name string `json:"nome"`
}

type Group struct {
	ID, Name, Zone string
	Admin          bool
	Members        []Member
}

const InitialZone = "America/Sao_Paulo"

var ZoneChanged = errors.New("O fuso da família mudou. Atualize Hoje e confira o horário antes de tentar novamente.")

type ZoneChange struct {
	Group    string `json:"familia"`
	Key      string `json:"chave"`
	Previous string `json:"fuso_anterior"`
	Zone     string `json:"fuso"`
}

func validZone(zone string) bool {
	if zone == "" || zone == "Local" || zone == "localtime" || zone == "posixrules" || len(zone) > 100 || path.Clean(zone) != zone ||
		strings.HasPrefix(zone, "posix/") || strings.HasPrefix(zone, "right/") {
		return false
	}
	_, err := time.LoadLocation(zone)
	return err == nil
}

func (s Service) Create(ctx context.Context, user, name string) (string, error) {
	name = strings.TrimSpace(name)
	if !validName(name) {
		return "", validacao.New("nome", "familia_invalida", "Informe o nome da família com até 100 bytes.")
	}
	var group string
	err := s.DB.QueryRowContext(ctx, `WITH nova AS (
 INSERT INTO app.familias(nome,fuso) VALUES($1,$2) RETURNING id)
 INSERT INTO app.membros(familia_id,usuario_id,administrador) SELECT id,$3,true FROM nova
 RETURNING familia_id`, name, InitialZone, user).Scan(&group)
	return group, err
}

func (s Service) ChangeZone(ctx context.Context, user string, change ZoneChange) (Result, error) {
	authorize := func(_ *sql.Tx, admin bool) error {
		if !admin {
			return Unavailable
		}
		return nil
	}
	return s.ExecuteAuthorized(ctx, user, change.Group, change.Key, change, authorize, func(tx *sql.Tx, zone, _ string) error {
		if !validZone(change.Zone) {
			return validacao.New("fuso", "fuso_invalido", "Use um fuso horário válido, como America/Manaus.")
		}
		if change.Previous == "" {
			return validacao.New("fuso_anterior", "fuso_ausente", "Consulte o fuso atual da família em Hoje.")
		}
		if change.Previous != zone {
			return ZoneChanged
		}
		_, err := tx.ExecContext(ctx, "UPDATE app.familias SET fuso=$2 WHERE id=$1", change.Group, change.Zone)
		return err
	})
}

func (s Service) Groups(ctx context.Context, user string) ([]Group, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT f.id,f.nome,f.fuso,m.administrador,u.id,u.nome
 FROM app.membros m JOIN app.familias f ON f.id=m.familia_id
 JOIN app.membros outro ON outro.familia_id=f.id AND outro.ativo
 JOIN app.usuarios u ON u.id=outro.usuario_id
 WHERE m.usuario_id=$1 AND m.ativo ORDER BY f.nome,f.id,u.nome`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var groups []Group
	for rows.Next() {
		var g Group
		var member Member
		if err := rows.Scan(&g.ID, &g.Name, &g.Zone, &g.Admin, &member.ID, &member.Name); err != nil {
			return nil, err
		}
		if len(groups) == 0 || groups[len(groups)-1].ID != g.ID {
			groups = append(groups, g)
		}
		last := &groups[len(groups)-1]
		last.Members = append(last.Members, member)
	}
	return groups, rows.Err()
}

func (s Service) Invite(ctx context.Context, user, group string) (string, error) {
	token := rand.Text()
	result, err := s.DB.ExecContext(ctx, `INSERT INTO app.convites(token_hash,familia_id,criado_por)
 SELECT $1,familia_id,usuario_id FROM app.membros
 WHERE familia_id::text=$2 AND usuario_id=$3 AND ativo AND administrador`, digest(token), group, user)
	if err != nil {
		return "", err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return "", Unavailable
	}
	return token, nil
}

const eligible = ` FROM app.convites c
 JOIN app.membros autor ON autor.familia_id=c.familia_id AND autor.usuario_id=c.criado_por
 JOIN app.familias f ON f.id=c.familia_id
 WHERE c.token_hash=$1 AND c.aceito_em IS NULL AND c.expira>clock_timestamp()
 AND autor.ativo AND autor.administrador AND NOT EXISTS (
 SELECT 1 FROM app.membros m WHERE m.familia_id=c.familia_id AND m.usuario_id=$2)`

func (s Service) Preview(ctx context.Context, user, token string) (string, error) {
	var name string
	err := s.DB.QueryRowContext(ctx, "SELECT f.nome"+eligible, digest(token), user).Scan(&name)
	if err == sql.ErrNoRows {
		return "", Unavailable
	}
	return name, err
}

func (s Service) Accept(ctx context.Context, user, token string) (string, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var group string
	err = tx.QueryRowContext(ctx, "SELECT f.id"+eligible+" FOR UPDATE OF c", digest(token), user).Scan(&group)
	if err == sql.ErrNoRows {
		return "", Unavailable
	}
	if err != nil {
		return "", err
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO app.membros(familia_id,usuario_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, group, user)
	if err != nil {
		return "", err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return "", Unavailable
	}
	result, err = tx.ExecContext(ctx, `UPDATE app.convites SET aceito_por=$2,aceito_em=clock_timestamp()
 WHERE token_hash=$1 AND expira>clock_timestamp() AND aceito_em IS NULL`, digest(token), user)
	if err != nil {
		return "", err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return "", Unavailable
	}
	return group, tx.Commit()
}
