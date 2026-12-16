package caes

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"github.com/edemuner/diaurio/internal/familia"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
)

const MaxPhoto = 5 << 20

var slots = make(chan struct{}, 2)

func (s Service) save(src io.ReadSeeker) (string, error) {
	if src == nil {
		return "", nil
	}
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	default:
		return "", familia.Busy
	}
	cfg, kind, err := image.DecodeConfig(src)
	if err != nil || (kind != "jpeg" && kind != "png") || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 16000000/cfg.Height {
		return "", InvalidPhoto
	}
	if _, err = src.Seek(0, 0); err != nil {
		return "", err
	}
	img, _, err := image.Decode(src)
	if err != nil {
		return "", InvalidPhoto
	}
	tmp, err := os.CreateTemp(s.Dir, "upload-")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	hash := sha256.New()
	err = jpeg.Encode(io.MultiWriter(tmp, hash), img, nil)
	closeErr := tmp.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	name := fmt.Sprintf("%x.jpg", hash.Sum(nil))
	return name, os.Rename(tmp.Name(), filepath.Join(s.Dir, name))
}

func (s Service) Photo(ctx context.Context, user, id string) (*os.File, error) {
	var name string
	err := s.DB.QueryRowContext(ctx, `SELECT c.foto FROM app.caes c JOIN app.membros m USING(familia_id)
 WHERE m.ativo AND m.usuario_id=$1 AND c.id::text=$2 AND c.foto IS NOT NULL`, user, id).Scan(&name)
	if err == sql.ErrNoRows {
		return nil, familia.Unavailable
	}
	if err != nil {
		return nil, err
	}
	return os.Open(filepath.Join(s.Dir, name))
}
