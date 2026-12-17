package web

import (
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/edemuner/diaurio/internal/exportacao"
)

func (a *application) download(w http.ResponseWriter, r *http.Request, user string) error {
	// Preparar o ZIP inteiro antes de responder permite sinalizar anexos ausentes.
	file, err := os.CreateTemp("", "diaurio-*")
	if err != nil {
		return err
	}
	defer file.Close()
	if err = os.Remove(file.Name()); err != nil {
		return err
	}
	if err = exportacao.Write(r.Context(), a.service.DB, a.dogs.Dir, user, r.URL.Query().Get("familia"), file); err != nil {
		return err
	}
	size, err := file.Seek(0, io.SeekCurrent)
	if err != nil {
		return err
	}
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	http.NewResponseController(w).SetWriteDeadline(time.Now().Add(2 * time.Minute))
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="diaurio.zip"`)
	w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	if _, err = io.Copy(w, file); err != nil {
		a.log.With("request_id", w.Header().Get("X-Request-ID")).Error("falha ao enviar exportação")
	}
	return nil
}
