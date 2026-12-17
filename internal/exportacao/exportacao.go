// Package exportacao gera um arquivo portátil de uma família por vez.
package exportacao

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/edemuner/diaurio/internal/familia"
)

// A lista explícita evita publicar campos internos quando o esquema evoluir.
// A ordem é estável para comparar duas instalações após uma restauração.
var tables = []struct{ name, query string }{
	{"familia", "SELECT id,nome,fuso FROM app.familias WHERE id=$1"},
	{"membros", `SELECT usuario_id,nome,administrador,ativo FROM app.membros
 JOIN app.usuarios ON id=usuario_id WHERE familia_id=$1 ORDER BY usuario_id`},
	{"caes", `SELECT id,autor,nome,nascimento::text,criado_em,
 perfil->>'Breed' AS raca,perfil->>'Sex' AS sexo,perfil->>'Neutered' AS castrado,
 perfil->>'Allergies' AS alergias,perfil->>'Conditions' AS condicoes,
 perfil->>'Diet' AS restricoes,perfil->>'Notes' AS notas,'fotos/'||foto AS foto
 FROM app.caes WHERE familia_id=$1 ORDER BY id`},
	{"pesagens", "SELECT id,cao_id,autor,dia::text,gramas FROM app.pesagens WHERE familia_id=$1 ORDER BY dia,ordem"},
	{"operacoes", "SELECT id,autor FROM app.operacoes WHERE familia_id=$1 ORDER BY id"},
	{"tarefas", `SELECT id,operacao_id,cao_id,responsavel,titulo,fuso,inicio,repeticao,horas,fim::text,antecedencia
 FROM app.tarefas WHERE familia_id=$1 ORDER BY id`},
	{"ocorrencias", `SELECT id,cao_id,tarefa_id,prevista,aviso,adiamento_id,assumida_por
 FROM app.ocorrencias WHERE familia_id=$1 ORDER BY prevista,id`},
	{"medicamentos", "SELECT id,nome FROM app.medicamentos WHERE familia_id=$1 ORDER BY id"},
	{"tratamentos", `SELECT tarefa_id,cao_id,medicamento_id,dose::text,unidade
 FROM app.tratamentos WHERE familia_id=$1 ORDER BY tarefa_id`},
	{"atividades", `SELECT id,operacao_id,cao_id,tipo,instante,gramas,notas,ocorrencia_id,medicamento,dose::text,unidade
 FROM app.atividades WHERE familia_id=$1 ORDER BY instante,ordem`},
	{"despesas", "SELECT operacao_id,data::text,categoria,pagador,centavos FROM app.despesas WHERE familia_id=$1 ORDER BY data,operacao_id"},
	{"rateios", "SELECT operacao_id,cao_id,centavos FROM app.rateios WHERE familia_id=$1 ORDER BY operacao_id,cao_id"},
}

func Write(ctx context.Context, db *sql.DB, dir, user, group string, out io.Writer) error {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(ctx, `SELECT familia_id FROM app.membros
 WHERE familia_id::text=$1 AND usuario_id=$2 AND ativo`, group, user).Scan(&id)
	if err == sql.ErrNoRows {
		return familia.Unavailable
	}
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "SET LOCAL TIME ZONE 'UTC'"); err != nil {
		return err
	}
	z := zip.NewWriter(out)
	for _, table := range tables {
		if err = writeTable(ctx, tx, z, id, table.name, table.query); err != nil {
			return err
		}
	}
	rows, err := tx.QueryContext(ctx, "SELECT DISTINCT foto FROM app.caes WHERE familia_id=$1 AND foto IS NOT NULL ORDER BY foto", id)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			return err
		}
		if err = photo(z, dir, name); err != nil {
			return err
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	return z.Close()
}

// Duas leituras na mesma fotografia do banco permitem gravar os dois formatos
// linha a linha sem manter todo o histórico em memória.
func writeTable(ctx context.Context, tx *sql.Tx, z *zip.Writer, id, name, query string) error {
	w, err := z.Create(name + ".json")
	if err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, "SELECT row_to_json(t) FROM ("+query+") t", id)
	if err != nil {
		return err
	}
	defer rows.Close()
	if _, err = io.WriteString(w, "["); err != nil {
		return err
	}
	sep := ""
	for rows.Next() {
		var data []byte
		if err = rows.Scan(&data); err != nil {
			return err
		}
		if _, err = fmt.Fprintf(w, "%s%s", sep, data); err != nil {
			return err
		}
		sep = ",\n"
	}
	if err = rows.Err(); err != nil {
		return err
	}
	if _, err = io.WriteString(w, "]\n"); err != nil {
		return err
	}

	w, err = z.Create(name + ".csv")
	if err != nil {
		return err
	}
	rows, err = tx.QueryContext(ctx, query, id)
	if err != nil {
		return err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return err
	}
	writer := csv.NewWriter(w)
	if err = writer.Write(columns); err != nil {
		return err
	}
	values := make([]any, len(columns))
	dest := make([]any, len(columns))
	for i := range values {
		dest[i] = &values[i]
	}
	for rows.Next() {
		if err = rows.Scan(dest...); err != nil {
			return err
		}
		for i, v := range values {
			columns[i] = cell(v)
		}
		if err = writer.Write(columns); err != nil {
			return err
		}
	}
	writer.Flush()
	if err = writer.Error(); err != nil {
		return err
	}
	return rows.Err()
}

func cell(v any) string {
	if v == nil {
		return ""
	}
	if t, ok := v.(time.Time); ok {
		return t.UTC().Format(time.RFC3339Nano)
	}
	s := fmt.Sprint(v)
	if trimmed := strings.TrimSpace(s); trimmed != "" && strings.ContainsAny(trimmed[:1], "=+-@") {
		return "'" + s
	}
	return s
}

var filename = regexp.MustCompile(`^[0-9a-f]{64}\.jpg$`)

func photo(z *zip.Writer, dir, name string) error {
	if !filename.MatchString(name) {
		return fmt.Errorf("nome de foto inválido")
	}
	file, err := os.OpenInRoot(dir, name)
	if err != nil {
		return err
	}
	defer file.Close()
	w, err := z.CreateHeader(&zip.FileHeader{Name: "fotos/" + name, Method: zip.Store})
	if err != nil {
		return err
	}
	hash := sha256.New()
	if _, err = io.Copy(io.MultiWriter(w, hash), file); err != nil {
		return err
	}
	if name != fmt.Sprintf("%x.jpg", hash.Sum(nil)) {
		return fmt.Errorf("foto inconsistente")
	}
	return nil
}
