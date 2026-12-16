package caes

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/validacao"
)

type Service struct {
	DB  *sql.DB
	Dir string
}
type Profile struct{ Breed, Sex, Neutered, Allergies, Conditions, Diet, Notes string }
type Dog struct {
	Profile
	ID, Name, Birth, Age, Weight, Measured string
	Photo                                  bool
}

var Conflict = errors.New("Formulário já usado com outros dados. Volte às famílias e confira o registro antes de tentar novamente.")
var InvalidKey = errors.New("Formulário inválido. Volte ao início e tente novamente.")
var InvalidPhoto = validacao.New("foto", "foto_invalida", "Escolha uma foto JPEG ou PNG de até 5 MiB e 16 megapixels.")
var keyPattern = regexp.MustCompile("^[a-f0-9]{32}$")
var kgPattern = regexp.MustCompile(`^[0-9]{1,3}([.,][0-9]{1,3})?$`)

func Key() string       { return fmt.Sprintf("%x", randBytes()) }
func randBytes() []byte { b := make([]byte, 16); rand.Read(b); return b }

func grams(kg string) int {
	if !kgPattern.MatchString(kg) {
		return 0
	}
	whole, frac, _ := strings.Cut(strings.ReplaceAll(kg, ",", "."), ".")
	n, _ := strconv.Atoi(whole + (frac + "000")[:3])
	return n
}

func age(birth, today time.Time) string {
	months := (today.Year()-birth.Year())*12 + int(today.Month()-birth.Month())
	if today.Day() < birth.Day() {
		months--
	}
	switch {
	case months < 1:
		return "menos de 1 mês"
	case months == 1:
		return "1 mês"
	case months < 12:
		return fmt.Sprintf("%d meses", months)
	case months < 24:
		return "1 ano"
	default:
		return fmt.Sprintf("%d anos", months/12)
	}
}

func (s Service) List(ctx context.Context, user, group, today string) ([]Dog, error) {
	now, err := time.Parse(time.DateOnly, today)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT c.id,c.nome,c.nascimento,c.perfil,c.foto IS NOT NULL,p.gramas,p.dia
 FROM app.caes c JOIN app.membros m USING(familia_id)
 LEFT JOIN LATERAL (SELECT gramas,dia FROM app.pesagens WHERE cao_id=c.id ORDER BY dia DESC,ordem DESC LIMIT 1) p ON true
 WHERE m.ativo AND m.usuario_id=$1 AND c.familia_id=$2 ORDER BY c.criado_em,c.id`, user, group)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var dogs []Dog
	for rows.Next() {
		var d Dog
		var birth, day sql.NullTime
		var g sql.NullInt64
		var profile []byte
		if err := rows.Scan(&d.ID, &d.Name, &birth, &profile, &d.Photo, &g, &day); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(profile, &d.Profile); err != nil {
			return nil, err
		}
		if birth.Valid {
			d.Birth = birth.Time.Format("02/01/2006")
			d.Age = age(birth.Time, now)
		}
		if g.Valid {
			d.Weight = strings.TrimRight(strings.TrimRight(fmt.Sprintf("%d,%03d", g.Int64/1000, g.Int64%1000), "0"), ",")
			d.Measured = day.Time.Format("02/01/2006")
		}
		dogs = append(dogs, d)
	}
	return dogs, rows.Err()
}

func Today(zone string) (string, error) {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return "", err
	}
	return time.Now().In(loc).Format(time.DateOnly), nil
}

func validDate(day, today string) bool {
	t, err := time.Parse(time.DateOnly, day)
	return err == nil && t.Year() > 0 && day <= today
}

func validText(value string) bool {
	return len(value) <= 4000 && !strings.ContainsRune(value, 0) && utf8.ValidString(value)
}

func (s Service) Create(ctx context.Context, user, group, key, name, birth string, p Profile, photo io.ReadSeeker) error {
	name = strings.TrimSpace(name)
	if !keyPattern.MatchString(key) {
		return InvalidKey
	}
	if name == "" || len(name) > 200 || !validText(name) {
		return validacao.New("nome", "nome_invalido", "Informe o nome do cão com até 200 bytes.")
	}
	if p.Sex != "" && p.Sex != "Macho" && p.Sex != "Fêmea" {
		return validacao.New("sexo", "sexo_invalido", "Escolha uma das opções de sexo.")
	}
	if p.Neutered != "" && p.Neutered != "Sim" && p.Neutered != "Não" {
		return validacao.New("castrado", "castracao_invalida", "Escolha uma das opções de castração.")
	}
	for _, field := range []struct{ name, value string }{
		{"raca", p.Breed}, {"alergias", p.Allergies}, {"condicoes", p.Conditions},
		{"restricoes", p.Diet}, {"notas", p.Notes},
	} {
		if !validText(field.value) {
			return validacao.New(field.name, "texto_invalido", "Use texto válido com até 4.000 bytes.")
		}
	}
	var zone string
	err := s.DB.QueryRowContext(ctx, `SELECT fuso FROM app.familias f JOIN app.membros m ON f.id=m.familia_id WHERE f.id::text=$1 AND m.usuario_id=$2 AND ativo`, group, user).Scan(&zone)
	if err == sql.ErrNoRows {
		return familia.Unavailable
	}
	if err != nil {
		return err
	}
	today, err := Today(zone)
	if err != nil {
		return err
	}
	if birth != "" && !validDate(birth, today) {
		return validacao.New("nascimento", "nascimento_invalido", "Informe uma data de nascimento válida até hoje.")
	}
	file, err := s.save(photo)
	if err != nil {
		return err
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	var same bool
	err = s.DB.QueryRowContext(ctx, `INSERT INTO app.caes AS c(id,familia_id,autor,nome,nascimento,perfil,foto)
 SELECT $1,familia_id,usuario_id,$4,NULLIF($5,'')::date,$6,NULLIF($7,'') FROM app.membros
 WHERE familia_id=$2 AND usuario_id=$3 AND ativo
 ON CONFLICT(id) DO UPDATE SET id=c.id WHERE
 (c.familia_id,c.autor,c.nome,c.nascimento,c.perfil,c.foto) IS NOT DISTINCT FROM
 (excluded.familia_id,excluded.autor,excluded.nome,excluded.nascimento,excluded.perfil,excluded.foto)
 RETURNING true`, key, group, user, name, birth, string(data), file).Scan(&same)
	if err == sql.ErrNoRows {
		return Conflict
	}
	return err
}

func (s Service) Weigh(ctx context.Context, user, id, key, day, kg string) error {
	g := grams(kg)
	if !keyPattern.MatchString(key) {
		return InvalidKey
	}
	if g == 0 {
		return validacao.New("peso", "peso_invalido", "Informe de 0,001 a 999,999 kg, com até três casas decimais.")
	}
	var zone string
	var birth sql.NullTime
	err := s.DB.QueryRowContext(ctx, `SELECT f.fuso,c.nascimento FROM app.caes c JOIN app.membros m USING(familia_id) JOIN app.familias f ON f.id=c.familia_id WHERE m.ativo AND m.usuario_id=$1 AND c.id::text=$2`, user, id).Scan(&zone, &birth)
	if err == sql.ErrNoRows {
		return familia.Unavailable
	}
	if err != nil {
		return err
	}
	today, err := Today(zone)
	if err != nil {
		return err
	}
	if !validDate(day, today) || (birth.Valid && day < birth.Time.Format(time.DateOnly)) {
		return validacao.New("data", "data_invalida", "Use uma data válida até hoje, a partir do nascimento do cão.")
	}
	var same bool
	err = s.DB.QueryRowContext(ctx, `INSERT INTO app.pesagens AS p(id,familia_id,cao_id,autor,dia,gramas)
 SELECT $1,c.familia_id,c.id,m.usuario_id,$4,$5 FROM app.caes c JOIN app.membros m USING(familia_id)
 WHERE m.ativo AND m.usuario_id=$2 AND c.id=$3
 ON CONFLICT(id) DO UPDATE SET id=p.id WHERE
 (p.cao_id,p.autor,p.dia,p.gramas)=(excluded.cao_id,excluded.autor,excluded.dia,excluded.gramas)
 RETURNING true`, key, user, id, day, g).Scan(&same)
	if err == sql.ErrNoRows {
		return Conflict
	}
	return err
}
