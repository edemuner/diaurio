package web

import (
	"context"
	"net/http"
	"net/url"

	"github.com/edemuner/diaurio/internal/caes"
	"github.com/edemuner/diaurio/internal/familia"
)

// Cada formulário tem seu próprio estado, inclusive quando há vários cães na página.
type form struct {
	Values         url.Values
	Field, Message string
	ReselectPhoto  bool
}

func (f form) Error(name string) string {
	if f.Field == name {
		return f.Message
	}
	return ""
}

type home struct {
	familia.Group
	Today   string
	Dogs    []dog
	Profile form
}

type dog struct {
	caes.Dog
	Weigh form
}

type view struct {
	user                          string
	Groups                        []home
	Signup, Login, Family         form
	Registered                    bool
	Link, Preview, Token, Failure string
}

func (v view) Signed() bool { return v.user != "" }

func (a *application) loadHome(ctx context.Context, v *view) error {
	groups, err := a.service.Groups(ctx, v.user)
	if err != nil {
		return err
	}
	for _, g := range groups {
		today, err := caes.Today(g.Zone)
		if err != nil {
			return err
		}
		dogs, err := a.dogs.List(ctx, v.user, g.ID, today)
		if err != nil {
			return err
		}
		h := home{Group: g, Today: today}
		for _, d := range dogs {
			h.Dogs = append(h.Dogs, dog{Dog: d})
		}
		v.Groups = append(v.Groups, h)
	}
	return nil
}

// Só restaura entradas do formulário exibido e autorizado. Senhas, arquivos
// e tokens de convite nunca fazem parte dos valores de correção.
func (a *application) showError(r *http.Request, v *view, field string, err error) error {
	message := err.Error()
	restore := func(names ...string) form {
		values := url.Values{}
		for _, name := range names {
			values.Set(name, r.PostForm.Get(name))
		}
		return form{Values: values, Field: field, Message: message}
	}
	switch r.URL.Path {
	case "/cadastro":
		v.Signup = restore("nome", "email")
		return nil
	case "/entrar":
		v.Login = restore("email")
		return nil
	}
	if !v.Signed() {
		v.Login.Message = message
		return nil
	}
	if err == familia.Unavailable || err == caes.InvalidKey || err == caes.Conflict {
		v.Failure = message
		return nil
	}
	switch r.URL.Path {
	case "/caes", "/pesagens", "/familias":
		if err := a.loadHome(r.Context(), v); err != nil {
			return err
		}
	default:
		v.Failure = message
		return nil
	}
	if r.URL.Path == "/familias" {
		v.Family = restore("nome", "fuso")
		return nil
	}
	for i := range v.Groups {
		group := &v.Groups[i]
		if r.URL.Path == "/caes" {
			if group.ID != r.PostForm.Get("familia") {
				continue
			}
			group.Profile = restore("chave", "nome", "nascimento", "raca", "sexo", "castrado",
				"alergias", "condicoes", "restricoes", "notas")
			group.Profile.ReselectPhoto = field != "foto" && len(r.MultipartForm.File["foto"]) > 0
			return nil
		}
		for j := range group.Dogs {
			d := &group.Dogs[j]
			if d.ID == r.PostForm.Get("cao") {
				d.Weigh = restore("chave", "peso", "data")
				return nil
			}
		}
	}
	v.Failure = familia.Unavailable.Error()
	return nil
}
