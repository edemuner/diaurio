package web

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/edemuner/diaurio/internal/agenda"
	"github.com/edemuner/diaurio/internal/caes"
	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/rotina"
)

func TestOrientacaoPorOperacao(t *testing.T) {
	a := application{log: slog.New(slog.DiscardHandler)}
	unknown := errors.New("detalhe privado")
	done := time.Now()
	for _, tc := range []struct {
		pattern string
		err     error
		status  int
		code    string
		hint    string
	}{
		{"POST /entrar", familia.Unauthorized, 401, "nao_autorizado", "Confira seu e-mail e senha"},
		{"POST /caes", familia.Unauthorized, 401, "nao_autorizado", "Entre novamente"},
		{"POST /convidar", familia.Unavailable, 404, "indisponivel", "administrador ativo"},
		{"POST /familias/fuso", familia.Unavailable, 404, "indisponivel", "administrador ativo"},
		{"POST /familias/fuso", familia.ZoneChanged, 409, "fuso_alterado", "fuso da família mudou"},
		{"POST /familias/fuso", familia.Conflict, 409, "chave_reutilizada", "Confira o fuso atual"},
		{"POST /conferir", familia.Unavailable, 404, "indisponivel", "peça outro convite"},
		{"POST /aceitar", familia.Unavailable, 404, "indisponivel", "peça outro convite"},
		{"POST /avisos", familia.Unavailable, 404, "indisponivel", "Consulte a agenda"},
		{"GET /caes/{id}/foto", familia.Unavailable, 404, "indisponivel", "Foto indisponível"},
		{"GET /atividades", familia.Unavailable, 404, "indisponivel", "selecione o cão"},
		{"POST /atividades", familia.Unavailable, 404, "indisponivel", "cães selecionados"},
		{"GET /despesas", familia.Unavailable, 404, "indisponivel", "confira suas famílias"},
		{"POST /despesas", familia.Unavailable, 404, "indisponivel", "pagador"},
		{"POST /tarefas", familia.Unavailable, 404, "indisponivel", "responsável"},
		{"POST /tarefas/encerrar", familia.Unavailable, 404, "indisponivel", "quem criou a série"},
		{"POST /tarefas/encerrar", familia.Conflict, 409, "chave_reutilizada", "Confira a agenda"},
		{"POST /tarefas/encerrar", &agenda.ReservedDose{ID: "dose"}, 409, "dose_assumida", "Confira a reserva"},
		{"GET /doses", familia.Unavailable, 404, "indisponivel", "confira as doses"},
		{"GET /doses", agenda.AlreadyClosed, 409, "serie_encerrada", "Atualize Hoje"},
		{"POST /ocorrencias", familia.Unavailable, 404, "indisponivel", "confira a agenda"},
		{"POST /pesagens", caes.Conflict, 409, "chave_reutilizada", "Confira a pesagem"},
		{"POST /despesas", familia.Conflict, 409, "chave_reutilizada", "Ver gastos"},
		{"POST /atividades", familia.Conflict, 409, "chave_reutilizada", "histórico"},
		{"POST /atividades", fmt.Errorf("privado: %w", &rotina.Repeat{Recent: []rotina.Activity{{ID: "ultima"}}}), 409, "refeicao_recente", "30 minutos"},
		{"POST /doses", &agenda.Conflict{Current: agenda.Occurrence{ID: "atual", Claimant: "Ana"}}, 409, "ocorrencia_alterada", "dose já foi assumida"},
		{"POST /ocorrencias", &agenda.Conflict{Current: agenda.Occurrence{ID: "atual", Done: &done}}, 409, "ocorrencia_alterada", "conclusão"},
		{"POST /entrar", tooManyAttempts, 429, "limite_atingido", "um minuto"},
		{"POST /caes", familia.Busy, 429, "limite_atingido", "servidor está ocupado"},
		{"GET /hoje", unknown, 503, "servico_indisponivel", "Tente novamente mais tarde"},
		{"POST /cadastro", unknown, 503, "servico_indisponivel", "Tente entrar"},
		{"POST /tarefas", unknown, 503, "servico_indisponivel", "Confira se a alteração foi salva"},
	} {
		t.Run(tc.pattern+" "+tc.code, func(t *testing.T) {
			method, path, _ := strings.Cut(tc.pattern, " ")
			r := httptest.NewRequest(method, strings.Replace(path, "{id}", "privado", 1), nil)
			mux := http.NewServeMux()
			mux.HandleFunc(tc.pattern, func(w http.ResponseWriter, r *http.Request) {
				a.failure(w, r, tc.err)
			})
			w := httptest.NewRecorder()
			accessLog(nil, mux).ServeHTTP(w, r)
			p := checkProblem(t, w, tc.status, tc.code, "")
			if !strings.Contains(p.Message, tc.hint) || strings.Contains(w.Body.String(), "privado") {
				t.Fatalf("orientação inesperada: %s", w.Body)
			}
			if (p.Reservation != nil && p.Reservation.ID == "dose") != (tc.code == "dose_assumida") ||
				(p.Current != nil && p.Current.ID == "atual") != (tc.code == "ocorrencia_alterada") ||
				(len(p.Recent) == 1 && p.Recent[0].ID == "ultima") != (tc.code == "refeicao_recente") {
				t.Fatalf("contexto de conflito inesperado: %s", w.Body)
			}
		})
	}
}
