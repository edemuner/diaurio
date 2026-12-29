package web

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"unicode/utf8"

	"github.com/edemuner/diaurio/internal/agenda"
	"github.com/edemuner/diaurio/internal/caes"
	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/rotina"
	"github.com/edemuner/diaurio/internal/validacao"
)

var invalidBody = errors.New("Não foi possível ler os dados enviados. Confira o formulário e tente novamente.")
var invalidFormat = errors.New("Formato de envio incompatível. Atualize a página e envie o formulário novamente.")
var tooManyAttempts = errors.New("Muitas tentativas. Aguarde um minuto e tente novamente.")

func readFields(w http.ResponseWriter, r *http.Request) (map[string]string, error) {
	format, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		return nil, invalidFormat
	}
	fields := make(map[string]string)
	if format == "multipart/form-data" && r.URL.Path == "/caes" {
		r.Body = http.MaxBytesReader(w, r.Body, caes.MaxPhoto+65536)
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				return nil, caes.InvalidPhoto
			}
			return nil, invalidBody
		}
		for key, values := range r.MultipartForm.Value {
			fields[key] = values[0]
		}
		return fields, nil
	}
	limit := int64(8192)
	if r.URL.Path == "/caes" {
		// Campos de texto de até 4.000 bytes cada, incluindo escapes JSON.
		limit = 128 << 10
	}
	var object map[string]any
	if err := readObject(w, r, limit, &object); err != nil {
		return nil, err
	}
	for key, value := range object {
		text, ok := value.(string)
		if !ok || key == "foto" {
			return nil, invalidBody
		}
		fields[key] = text
	}
	return fields, nil
}

func readObject(w http.ResponseWriter, r *http.Request, limit int64, dest any) error {
	format, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || format != "application/json" {
		return invalidFormat
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	body = bytes.TrimSpace(body)
	if err != nil || len(body) == 0 || body[0] != '{' || !utf8.Valid(body) {
		return invalidBody
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if decoder.Decode(dest) != nil || decoder.Decode(new(any)) != io.EOF {
		return invalidBody
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

type problem struct {
	Reservation *agenda.ReservedDose `json:"reserva,omitempty"`
	Current     *agenda.Occurrence   `json:"atual,omitempty"`
	Recent      []rotina.Activity    `json:"recentes,omitempty"`
	Code        string               `json:"code"`
	Field       string               `json:"field,omitempty"`
	Message     string               `json:"message"`
}

func denyOrigin(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 403, problem{Code: "origem_invalida", Message: "Não foi possível validar a origem do envio. Abra o DiÁUrio e tente novamente por lá."})
}

// A orientação depende da operação, sem distinguir recurso inexistente de acesso negado.
func unavailableMessage(pattern string) string {
	switch pattern {
	case "POST /familias/fuso":
		return "Só um administrador ativo da família pode alterar o fuso horário. Confira a conta e a família selecionadas."
	case "POST /convidar":
		return "Só um administrador ativo da família pode criar convites. Confira a conta e a família selecionadas."
	case "POST /conferir", "POST /aceitar":
		return "Convite indisponível para esta conta. Confira o link ou peça outro convite."
	case "POST /avisos":
		return "O servidor está sem envio de avisos. Consulte a agenda em Hoje."
	case "GET /caes/{id}/foto":
		return "Foto indisponível. Atualize Hoje e confira o perfil do cão."
	case "POST /pesagens", "GET /atividades":
		return "Cão indisponível para esta conta. Atualize Hoje e selecione o cão novamente."
	case "POST /atividades":
		return "Não foi possível registrar a atividade. Atualize Hoje e confira a família e os cães selecionados."
	case "POST /tarefas", "POST /tratamentos":
		return "Não foi possível agendar. Atualize Hoje e confira a família, o cão e o responsável selecionados."
	case "GET /doses", "POST /doses":
		return "Dose indisponível. Atualize Hoje e confira as doses na agenda da família."
	case "POST /tarefas/encerrar":
		return "Série indisponível. Só quem criou a série ou um administrador ativo da família pode encerrá-la. Atualize Hoje."
	case "POST /ocorrencias":
		return "Ocorrência indisponível. Atualize Hoje e confira a agenda da família."
	case "POST /despesas":
		return "Não foi possível registrar a despesa. Atualize Hoje e confira a família, o pagador e os cães selecionados."
	default:
		return "Família indisponível para esta conta. Atualize Hoje e confira suas famílias."
	}
}

func reusedKeyMessage(path string) string {
	const used = "Este formulário já foi usado. "
	switch path {
	case "/familias/fuso":
		return used + "Confira o fuso atual da família em Hoje antes de tentar novamente."
	case "/caes":
		return used + "Confira os cães da família em Hoje antes de cadastrar novamente."
	case "/pesagens":
		return used + "Confira a pesagem em Hoje antes de registrar outra."
	case "/despesas":
		return used + "Confira a compra em Ver gastos antes de registrar outra."
	case "/tarefas", "/tarefas/encerrar", "/tratamentos", "/ocorrencias", "/doses":
		return used + "Confira a agenda em Hoje antes de tentar novamente."
	default:
		return used + "Confira o histórico antes de registrar novamente."
	}
}

func failureMessage(r *http.Request) string {
	if r.URL.Path == "/cadastro" {
		return "Não foi possível confirmar o cadastro. Tente entrar antes de criar a conta de novo."
	}
	if r.Method == http.MethodPost && r.URL.Path != "/entrar" && r.URL.Path != "/conferir" {
		return "Não foi possível confirmar o resultado. Confira se a alteração foi salva antes de tentar novamente."
	}
	return "Serviço indisponível. Tente novamente mais tarde."
}

func (a *application) failure(w http.ResponseWriter, r *http.Request, err error) {
	var validation *validacao.Error
	var repeat *rotina.Repeat
	var conflict *agenda.Conflict
	var reserved *agenda.ReservedDose
	var status int
	var p problem
	switch {
	case errors.As(err, &validation):
		status, p.Code, p.Field = 400, validation.Code, validation.Field
		p.Message = validation.Message
		if validation == familia.EmailTaken {
			status = http.StatusConflict
		}
		res := w.(*response)
		res.field, res.reason = p.Field, p.Code
	case err == invalidBody:
		status, p.Code, p.Message = 400, "dados_invalidos", err.Error()
	case err == invalidFormat:
		status, p.Code, p.Message = 415, "formato_invalido", err.Error()
	case err == caes.InvalidKey:
		status, p.Code, p.Message = 400, "chave_invalida", err.Error()
	case err == familia.Unauthorized:
		status, p.Code = 401, "nao_autorizado"
		p.Message = err.Error()
		if r.URL.Path == "/entrar" {
			p.Message = "Confira seu e-mail e senha e tente novamente."
		}
	case err == familia.Unavailable:
		status, p.Code = 404, "indisponivel"
		p.Message = unavailableMessage(r.Pattern)
	case err == familia.ZoneChanged:
		status, p.Code, p.Message = 409, "fuso_alterado", err.Error()
	case err == agenda.AlreadyClosed:
		status, p.Code, p.Message = 409, "serie_encerrada", err.Error()
	case errors.As(err, &reserved):
		status, p.Code, p.Reservation = 409, "dose_assumida", reserved
		p.Message = reserved.Error()
	case errors.As(err, &conflict):
		status, p.Code, p.Current = 409, "ocorrencia_alterada", &conflict.Current
		p.Message = conflict.Error()
	case errors.As(err, &repeat):
		status, p.Code, p.Recent = 409, "refeicao_recente", repeat.Recent
		p.Message = repeat.Error()
	case err == caes.Conflict || err == familia.Conflict:
		status, p.Code = 409, "chave_reutilizada"
		p.Message = reusedKeyMessage(r.URL.Path)
	case err == tooManyAttempts || err == familia.Busy:
		status, p.Code, p.Message = 429, "limite_atingido", err.Error()
	default:
		a.log.With("request_id", w.Header().Get("X-Request-ID")).Error("falha ao processar solicitação", "rota", r.Pattern)
		status, p.Code, p.Message = 503, "servico_indisponivel", failureMessage(r)
	}
	writeJSON(w, status, p)
}
