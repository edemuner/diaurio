package familia

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/edemuner/diaurio/internal/validacao"
	"golang.org/x/crypto/argon2"
)

type Service struct{ DB *sql.DB }

var (
	InvalidName   = validacao.New("nome", "nome_invalido", "Informe seu nome com até 100 bytes.")
	InvalidEmail  = validacao.New("email", "email_invalido", "Informe um e-mail válido com até 254 bytes.")
	ShortPassword = validacao.New("senha", "senha_curta", "Use uma senha de pelo menos 12 caracteres.")
	LongPassword  = validacao.New("senha", "senha_longa", "Use uma senha de até 256 caracteres.")
	Unauthorized  = errors.New("Entre novamente ou confira seu e-mail e senha.")
	Conflict      = errors.New("Não foi possível cadastrar essa conta.")
	Unavailable   = errors.New("Grupo ou convite indisponível.")
	Busy          = errors.New("Muitas tentativas. Aguarde um minuto.")
)

func digest(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// Limita a memória usada por derivações simultâneas.
var slots = make(chan struct{}, 2)

func derive(password string, salt []byte) ([]byte, error) {
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
		return argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32), nil
	default:
		return nil, Busy
	}
}

func validName(name string) bool { return name != "" && len(name) <= 100 }
func newPassword(password string) ([]byte, []byte, error) {
	if !utf8.ValidString(password) {
		return nil, nil, validacao.New("senha", "senha_invalida", "Use uma senha com caracteres válidos.")
	}
	length := utf8.RuneCountInString(password)
	if length < 12 {
		return nil, nil, ShortPassword
	}
	if length > 256 {
		return nil, nil, LongPassword
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	hash, err := derive(password, salt)
	return salt, hash, err
}

func (s Service) Register(ctx context.Context, name, email, password string) error {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	addr, err := mail.ParseAddress(email)
	if !validName(name) {
		return InvalidName
	}
	if len(email) > 254 || err != nil || addr.Address != email {
		return InvalidEmail
	}
	salt, hash, err := newPassword(password)
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx, `INSERT INTO app.usuarios(nome,email,sal,senha_hash) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, name, email, salt, hash)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return Conflict
	}
	return nil
}

func (s Service) Login(ctx context.Context, email, password string) (string, error) {
	var id string
	var salt, hash []byte
	err := s.DB.QueryRowContext(ctx, "SELECT id,sal,senha_hash FROM app.usuarios WHERE email=$1", strings.ToLower(strings.TrimSpace(email))).Scan(&id, &salt, &hash)
	if err != nil && err != sql.ErrNoRows {
		return "", err
	}
	candidate, err := derive(password, salt)
	if err != nil {
		return "", err
	}
	if subtle.ConstantTimeCompare(hash, candidate) != 1 {
		return "", Unauthorized
	}
	token := rand.Text()
	// Confere novamente a senha sob bloqueio para serializar com a recuperação.
	result, err := s.DB.ExecContext(ctx, `INSERT INTO app.sessoes(token_hash,usuario_id)
 SELECT $1,id FROM app.usuarios WHERE id=$2 AND senha_hash=$3 FOR SHARE`, digest(token), id, hash)
	if err != nil {
		return "", err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return "", Unauthorized
	}
	return token, nil
}

func (s Service) Reset(ctx context.Context, email, password string) error {
	salt, hash, err := newPassword(password)
	if err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(ctx, `UPDATE app.usuarios SET sal=$1,senha_hash=$2 WHERE email=$3 RETURNING id`, salt, hash, strings.ToLower(strings.TrimSpace(email))).Scan(&id)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM app.sessoes WHERE usuario_id=$1", id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s Service) User(ctx context.Context, token string) (string, error) {
	var id string
	err := s.DB.QueryRowContext(ctx, "SELECT usuario_id FROM app.sessoes WHERE token_hash=$1 AND expira>now()", digest(token)).Scan(&id)
	if err == sql.ErrNoRows {
		return "", Unauthorized
	}
	return id, err
}

func (s Service) Logout(ctx context.Context, token string) error {
	_, err := s.DB.ExecContext(ctx, "DELETE FROM app.sessoes WHERE token_hash=$1", digest(token))
	return err
}
