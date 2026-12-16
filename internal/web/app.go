package web

import (
	"database/sql"
	_ "embed"
	"html/template"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/edemuner/diaurio/internal/familia"
)

//go:embed index.html
var html string
var page = template.Must(template.New("familia").Parse(html))

type view struct {
	Groups                        []familia.Group
	Signed                        bool
	Link, Preview, Token, Message string
}

type application struct {
	service  familia.Service
	log      *slog.Logger
	mu       sync.Mutex
	until    time.Time
	attempts map[string]int
}

func Application(db *sql.DB, log *slog.Logger) http.Handler {
	a := &application{service: familia.Service{DB: db}, log: log}
	mux := http.NewServeMux()
	mux.Handle("/healthz", Handler(db.PingContext, log))
	mux.HandleFunc("GET /{$}", a.handle)
	for _, path := range []string{"cadastro", "entrar", "sair", "familias", "convidar", "conferir", "aceitar"} {
		mux.HandleFunc("POST /"+path, a.handle)
	}
	return http.NewCrossOriginProtection().Handler(mux)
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
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if r.ParseForm() != nil {
			http.Error(w, "Dados inválidos.", 400)
			return
		}
	}
	v := view{}
	err := a.run(w, r, &v)
	status := 200
	switch err {
	case nil:
		if r.Method == "POST" && v.Link == "" && v.Preview == "" && v.Message == "" {
			http.Redirect(w, r, "/", 303)
			return
		}
	case familia.Invalid:
		status = 400
	case familia.Unauthorized:
		status = 401
	case familia.Unavailable:
		status = 404
	case familia.Conflict:
		status = 409
	case familia.Busy:
		status = 429
	default:
		a.log.Error("falha ao processar solicitação", "rota", r.Pattern)
		http.Error(w, "Serviço indisponível.", 503)
		return
	}
	if err != nil {
		v.Message = err.Error()
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if page.Execute(w, v) != nil {
		a.log.Error("falha ao exibir página")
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
		if r.Method == "GET" {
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
		if err == familia.Unauthorized && r.Method == "GET" {
			return nil
		}
		return err
	}
	v.Signed = true
	switch r.URL.Path {
	case "/":
		v.Groups, err = s.Groups(ctx, user)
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
