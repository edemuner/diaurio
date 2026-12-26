package familia

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"

	"github.com/edemuner/diaurio/internal/validacao"
)

type Result struct {
	ID string `json:"operacao"`
}

var Conflict = errors.New("Esta chave já foi usada com outros dados. Confira o histórico antes de registrar novamente.")
var keyPattern = regexp.MustCompile("^[a-f0-9]{32}$")
var groupID = regexp.MustCompile("^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$")

// Execute autoriza a escrita e coordena a chave de reenvio dos domínios da família.
// A função só roda no primeiro envio e participa da mesma transação.
func (s Service) Execute(ctx context.Context, user, group, key string, request any, write func(tx *sql.Tx, zone, operation string) error) (Result, error) {
	return s.execute(ctx, user, group, key, request, false, write)
}

func (s Service) execute(ctx context.Context, user, group, key string, request any, adminOnly bool, write func(tx *sql.Tx, zone, operation string) error) (Result, error) {
	var result Result
	if !keyPattern.MatchString(key) {
		return result, validacao.New("chave", "chave_invalida", "Chave de reenvio inválida. Abra o formulário novamente.")
	}
	if !groupID.MatchString(group) {
		return result, Unavailable
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	// A revisão da família já é atualizada pelo gatilho de app.operacoes.
	// Bloqueie a linha antes de ler o fuso para ordenar agendamentos e trocas.
	var zone string
	err = tx.QueryRowContext(ctx, `SELECT f.fuso FROM app.membros m JOIN app.familias f ON f.id=m.familia_id
 WHERE m.familia_id=$1 AND m.usuario_id=$2 AND m.ativo AND (NOT $3 OR m.administrador)
 FOR SHARE OF m FOR NO KEY UPDATE OF f`, group, user, adminOnly).Scan(&zone)
	if err == sql.ErrNoRows {
		return result, Unavailable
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
