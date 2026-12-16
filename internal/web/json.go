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

var invalidBody = errors.New("Confira os dados enviados.")
var invalidFormat = errors.New("Formato de envio inválido.")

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
	Current *agenda.Occurrence `json:"atual,omitempty"`
	Recent  []rotina.Activity  `json:"recentes,omitempty"`
	Code    string             `json:"code"`
	Field   string             `json:"field,omitempty"`
	Message string             `json:"message"`
}

func denyOrigin(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 403, problem{Code: "origem_invalida", Message: "Origem inválida."})
}

func (a *application) failure(w http.ResponseWriter, r *http.Request, err error) {
	var validation *validacao.Error
	var repeat *rotina.Repeat
	var conflict *agenda.Conflict
	var status int
	p := problem{Message: err.Error()}
	switch {
	case errors.As(err, &validation):
		status, p.Code, p.Field = 400, validation.Code, validation.Field
		res := w.(*response)
		res.field, res.reason = p.Field, p.Code
	case err == invalidBody:
		status, p.Code = 400, "dados_invalidos"
	case err == invalidFormat:
		status, p.Code = 415, "formato_invalido"
	case err == caes.InvalidKey:
		status, p.Code = 400, "chave_invalida"
	case err == familia.Unauthorized:
		status, p.Code = 401, "nao_autorizado"
	case err == familia.Unavailable:
		status, p.Code = 404, "indisponivel"
	case err == familia.Conflict:
		status, p.Code = 409, "conta_indisponivel"
	case errors.As(err, &conflict):
		status, p.Code, p.Current = 409, "ocorrencia_alterada", &conflict.Current
	case errors.As(err, &repeat):
		status, p.Code, p.Recent = 409, "refeicao_recente", repeat.Recent
	case err == caes.Conflict || err == rotina.Conflict:
		status, p.Code = 409, "chave_reutilizada"
	case err == familia.Busy:
		status, p.Code = 429, "limite_atingido"
	default:
		a.log.With("request_id", w.Header().Get("X-Request-ID")).Error("falha ao processar solicitação", "rota", r.Pattern)
		status = 503
		p = problem{Code: "servico_indisponivel", Message: "Serviço indisponível. Tente novamente mais tarde."}
	}
	writeJSON(w, status, p)
}
