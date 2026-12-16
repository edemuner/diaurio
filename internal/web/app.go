package web

import (
	"database/sql"
	_ "embed"
	"github.com/edemuner/diaurio/internal/caes"
	"html/template"
	"io"
	"log/slog"
	"mime/multipart"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/edemuner/diaurio/internal/familia"
)

//go:embed index.html
var html string
var page = template.Must(template.New("familia").Funcs(template.FuncMap{"key": caes.Key}).Parse(html))

type home struct {
	familia.Group
	Today string
	Dogs  []caes.Dog
}
type view struct {
	SignupName, SignupEmail       string
	Groups                        []home
	Signed                        bool
	Link, Preview, Token, Message string
}

type application struct {
	dogs     caes.Service
	service  familia.Service
	log      *slog.Logger
	mu       sync.Mutex
	until    time.Time
	attempts map[string]int
}

func Application(db *sql.DB, log *slog.Logger) http.Handler {
	a := &application{dogs: caes.Service{DB: db, Dir: "/fotos"}, service: familia.Service{DB: db}, log: log}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health(db.PingContext))
	mux.HandleFunc("GET /{$}", a.handle)
	mux.HandleFunc("GET /caes/{id}/foto", a.handle)
	for _, path := range []string{"caes", "pesagens", "cadastro", "entrar", "sair", "familias", "convidar", "conferir", "aceitar"} {
		mux.HandleFunc("POST /"+path, a.handle)
	}
	return accessLog(log, http.NewCrossOriginProtection().Handler(mux))
}

func (a *application) limited(remote string) bool {
	ip, _, _ := net.SplitHostPort(remote)
	a.mu.Lock()
	defer a.mu.Unlock()
	if time.Now().After(a.until) {
		a.until = time.Now().Add(time.Minute)
		a.attempts = make(map[string]int)
	}
	a.attempts[ip]++
	return a.attempts[ip] > 12
}

func (a *application) handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "same-origin")
	w.Header().Set("X-Frame-Options", "DENY")
	if r.Method == "POST" {
		origin := r.Header.Get("Origin")
		if origin != "https://"+r.Host && origin != "http://"+r.Host {
			http.Error(w, "Origem inválida.", 403)
			return
		}
		if r.URL.Path == "/caes" {
			r.Body = http.MaxBytesReader(w, r.Body, caes.MaxPhoto+65536)
			if r.ParseMultipartForm(1<<20) != nil {
				http.Error(w, caes.Invalid.Error(), 400)
				return
			}
		} else {
			r.Body = http.MaxBytesReader(w, r.Body, 4096)
			if r.ParseForm() != nil {
				http.Error(w, "Dados inválidos.", 400)
				return
			}
		}
	}
	v := view{}
	err := a.run(w, r, &v)
	status := 200
	switch err {
	case nil:
		if r.PathValue("id") != "" {
			return
		}
		if r.Method == "POST" && v.Link == "" && v.Preview == "" && v.Message == "" {
			http.Redirect(w, r, "/", 303)
			return
		}
	case familia.InvalidName, familia.InvalidEmail, familia.ShortPassword, familia.LongPassword:
		res := w.(*response)
		switch err {
		case familia.InvalidName:
			res.field, res.reason = "nome", "nome_invalido"
		case familia.InvalidEmail:
			res.field, res.reason = "email", "email_invalido"
		case familia.ShortPassword:
			res.field, res.reason = "senha", "senha_curta"
		case familia.LongPassword:
			res.field, res.reason = "senha", "senha_longa"
		}
		v.SignupName, v.SignupEmail = r.PostForm.Get("nome"), r.PostForm.Get("email")
		status = 400
	case familia.Invalid, caes.Invalid:
		status = 400
	case familia.Unauthorized:
		status = 401
	case familia.Unavailable:
		status = 404
	case familia.Conflict, caes.Conflict:
		status = 409
	case familia.Busy:
		status = 429
	default:
		a.log.With("request_id", w.Header().Get("X-Request-ID")).Error("falha ao processar solicitação", "rota", r.Pattern)
		http.Error(w, "Serviço indisponível.", 503)
		return
	}
	if err != nil {
		v.Message = err.Error()
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if page.Execute(w, v) != nil {
		a.log.With("request_id", w.Header().Get("X-Request-ID")).Error("falha ao exibir página")
	}
}

func (a *application) run(w http.ResponseWriter, r *http.Request, v *view) error {
	ctx := r.Context()
	s := a.service
	p := r.PostForm.Get
	cookie := &http.Cookie{Name: "__Host-diaurio", Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 30 * 86400}
	if r.URL.Path == "/cadastro" || r.URL.Path == "/entrar" {
		if a.limited(r.RemoteAddr) {
			return familia.Busy
		}
		if r.URL.Path == "/cadastro" {
			if err := s.Register(ctx, p("nome"), p("email"), p("senha")); err != nil {
				return err
			}
			v.Message = "Conta criada. Entre com seu e-mail e senha."
			return nil
		}
		token, err := s.Login(ctx, p("email"), p("senha"))
		if err != nil {
			return err
		}
		cookie.Value = token
		http.SetCookie(w, cookie)
		return nil
	}
	current, err := r.Cookie(cookie.Name)
	if err != nil {
		if r.URL.Path == "/" {
			return nil
		}
		return familia.Unauthorized
	}
	if r.URL.Path == "/sair" {
		if err := s.Logout(ctx, current.Value); err != nil {
			return err
		}
		cookie.MaxAge = -1
		http.SetCookie(w, cookie)
		return nil
	}
	user, err := s.User(ctx, current.Value)
	if err != nil {
		if err == familia.Unauthorized && r.URL.Path == "/" {
			return nil
		}
		return err
	}
	v.Signed = true
	if id := r.PathValue("id"); id != "" {
		file, err := a.dogs.Photo(ctx, user, id)
		if err != nil {
			return err
		}
		defer file.Close()
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if _, err = io.Copy(w, file); err != nil {
			a.log.With("request_id", w.Header().Get("X-Request-ID")).Error("falha ao enviar foto")
		}
		return nil
	}
	switch r.URL.Path {
	case "/caes":
		var photo multipart.File
		if files := r.MultipartForm.File["foto"]; len(files) > 0 {
			if len(files) != 1 || files[0].Size > caes.MaxPhoto {
				return caes.Invalid
			}
			photo, err = files[0].Open()
			if err != nil {
				return err
			}
			defer photo.Close()
		}
		profile := caes.Profile{Breed: p("raca"), Sex: p("sexo"), Neutered: p("castrado"), Allergies: p("alergias"), Conditions: p("condicoes"), Diet: p("restricoes"), Notes: p("notas")}
		return a.dogs.Create(ctx, user, p("familia"), p("chave"), p("nome"), p("nascimento"), profile, photo)
	case "/pesagens":
		return a.dogs.Weigh(ctx, user, p("cao"), p("chave"), p("data"), p("peso"))
	case "/":
		groups, e := s.Groups(ctx, user)
		if e != nil {
			return e
		}
		for _, g := range groups {
			today, e := caes.Today(g.Zone)
			if e != nil {
				return e
			}
			dogs, e := a.dogs.List(ctx, user, g.ID, today)
			if e != nil {
				return e
			}
			v.Groups = append(v.Groups, home{g, today, dogs})
		}
	case "/familias":
		err = s.Create(ctx, user, p("nome"), p("fuso"))
	case "/convidar":
		v.Link, err = s.Invite(ctx, user, p("familia"))
	case "/conferir":
		v.Token = p("convite")
		v.Preview, err = s.Preview(ctx, user, v.Token)
	case "/aceitar":
		err = s.Accept(ctx, user, p("convite"))
	}
	return err
}
