package web

import (
	"database/sql"
	"embed"
	"io"
	"log/slog"
	"mime/multipart"
	"net"
	"net/http"
	"sync"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/edemuner/diaurio/internal/agenda"
	"github.com/edemuner/diaurio/internal/avisos"
	"github.com/edemuner/diaurio/internal/caes"
	"github.com/edemuner/diaurio/internal/despesas"
	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/rotina"
	"github.com/edemuner/diaurio/internal/saude"
	"github.com/edemuner/diaurio/internal/validacao"
)

//go:embed index.html
var html string

//go:embed app.js
var script string

//go:embed static/*
var assets embed.FS

type application struct {
	expenses   despesas.Service
	pushKey    string
	healthcare saude.Service
	schedule   agenda.Service
	dogs       caes.Service
	routine    rotina.Service
	service    familia.Service
	log        *slog.Logger
	mu         sync.Mutex
	until      time.Time
	attempts   map[string]int
}

func Application(db *sql.DB, log *slog.Logger) http.Handler {
	return WithPush(db, log, "")
}

func WithPush(db *sql.DB, log *slog.Logger, public string) http.Handler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	a := &application{
		expenses:   despesas.Service{DB: db},
		pushKey:    public,
		healthcare: saude.Service{DB: db},
		schedule:   agenda.Service{DB: db},
		routine:    rotina.Service{DB: db},
		dogs:       caes.Service{DB: db, Dir: "/fotos"},
		service:    familia.Service{DB: db},
		log:        log,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health(db.PingContext))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		io.WriteString(w, html)
	})
	mux.HandleFunc("GET /app.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		io.WriteString(w, script)
	})
	for name, mime := range map[string]string{"sw.js": "text/javascript", "manifest.webmanifest": "application/manifest+json", "icone-192.png": "image/png", "icone-512.png": "image/png"} {
		mux.HandleFunc("GET /"+name, func(w http.ResponseWriter, r *http.Request) {
			b, _ := assets.ReadFile("static/" + name)
			w.Header().Set("Content-Type", mime)
			w.Write(b)
		})
	}
	mux.HandleFunc("GET /eventos", a.events)
	mux.HandleFunc("GET /avisos", a.handle)
	mux.HandleFunc("POST /avisos", a.handle)
	mux.HandleFunc("POST /avisos/desativar", a.handle)
	mux.HandleFunc("GET /hoje", a.handle)
	mux.HandleFunc("POST /familias/fuso", a.handle)
	mux.HandleFunc("POST /tarefas/encerrar", a.handle)
	mux.HandleFunc("GET /exportacao", a.handle)
	mux.HandleFunc("GET /despesas", a.handle)
	mux.HandleFunc("POST /despesas", a.handle)
	mux.HandleFunc("GET /doses", a.handle)
	mux.HandleFunc("GET /atividades", a.handle)
	mux.HandleFunc("POST /atividades", a.handle)
	mux.HandleFunc("GET /caes/{id}/foto", a.handle)
	for _, path := range []string{"tratamentos", "doses", "tarefas", "ocorrencias", "caes", "pesagens", "cadastro", "entrar", "sair", "familias", "convidar", "conferir", "aceitar"} {
		mux.HandleFunc("POST /"+path, a.handle)
	}
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(denyOrigin))
	return accessLog(log, protection.Handler(mux))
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
	var fields map[string]string
	if r.Method == http.MethodPost {
		origin := r.Header.Get("Origin")
		if origin != "https://"+r.Host && origin != "http://"+r.Host {
			denyOrigin(w, r)
			return
		}
		switch r.URL.Path {
		case "/familias/fuso", "/despesas", "/avisos", "/tratamentos", "/doses", "/atividades", "/tarefas", "/tarefas/encerrar", "/ocorrencias":
		default:
			var err error
			fields, err = readFields(w, r)
			if err != nil {
				a.failure(w, r, err)
				return
			}
		}
	}
	data, err := a.run(w, r, fields)
	if err != nil {
		a.failure(w, r, err)
		return
	}
	if r.PathValue("id") == "" && r.URL.Path != "/exportacao" {
		if data == nil {
			data = map[string]bool{"ok": true}
		}
		writeJSON(w, 200, data)
	}
}

func (a *application) run(w http.ResponseWriter, r *http.Request, p map[string]string) (any, error) {
	ctx := r.Context()
	s := a.service
	cookie := &http.Cookie{Name: "__Host-diaurio", Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 30 * 86400}
	if r.URL.Path == "/cadastro" || r.URL.Path == "/entrar" {
		if a.limited(r.RemoteAddr) {
			return nil, tooManyAttempts
		}
		var token string
		var err error
		if r.URL.Path == "/cadastro" {
			token, err = s.Register(ctx, p["nome"], p["email"], p["senha"])
		} else {
			token, err = s.Login(ctx, p["email"], p["senha"])
		}
		if err != nil {
			return nil, err
		}
		cookie.Value = token
		http.SetCookie(w, cookie)
		return nil, nil
	}
	current, err := r.Cookie(cookie.Name)
	if err != nil {
		if r.URL.Path == "/hoje" {
			return guest(), nil
		}
		return nil, familia.Unauthorized
	}
	if r.URL.Path == "/sair" {
		if err := s.Logout(ctx, current.Value); err != nil {
			return nil, err
		}
		cookie.MaxAge = -1
		http.SetCookie(w, cookie)
		return nil, nil
	}
	user, err := s.User(ctx, current.Value)
	if err != nil {
		if err == familia.Unauthorized && r.URL.Path == "/hoje" {
			return guest(), nil
		}
		return nil, err
	}
	if id := r.PathValue("id"); id != "" {
		file, err := a.dogs.Photo(ctx, user, id)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		w.Header().Set("Content-Type", "image/jpeg")
		if _, err = io.Copy(w, file); err != nil {
			a.log.With("request_id", w.Header().Get("X-Request-ID")).Error("falha ao enviar foto")
		}
		return nil, nil
	}
	switch r.URL.Path {
	case "/exportacao":
		return nil, a.download(w, r, user)
	case "/avisos/desativar":
		return nil, avisos.Unsubscribe(ctx, s.DB, current.Value)
	case "/avisos":
		if r.Method != http.MethodPost {
			active, err := avisos.Subscribed(ctx, s.DB, current.Value)
			return map[string]any{"chave": a.pushKey, "ativo": active}, err
		}
		if a.pushKey == "" {
			return nil, familia.Unavailable
		}
		var subscription webpush.Subscription
		if err := readObject(w, r, 8192, &subscription); err != nil {
			return nil, err
		}
		return nil, avisos.Subscribe(ctx, s.DB, current.Value, subscription)
	case "/despesas":
		if r.Method == http.MethodGet {
			q := r.URL.Query()
			return a.expenses.List(ctx, user, q.Get("familia"), q.Get("mes"))
		}
		var expense despesas.Request
		if err := readObject(w, r, 128<<10, &expense); err != nil {
			return nil, err
		}
		return a.expenses.Register(ctx, user, expense)
	case "/tratamentos":
		var treatment saude.Treatment
		if err := readObject(w, r, 8192, &treatment); err != nil {
			return nil, err
		}
		return a.healthcare.Create(ctx, user, treatment)
	case "/doses":
		if r.Method != http.MethodPost {
			return a.healthcare.Review(ctx, user, r.URL.Query().Get("ocorrencia"))
		}
		var action saude.Action
		if err := readObject(w, r, 32<<10, &action); err != nil {
			return nil, err
		}
		return a.healthcare.Change(ctx, user, action)
	case "/tarefas":
		var task agenda.Task
		if err := readObject(w, r, 8192, &task); err != nil {
			return nil, err
		}
		return a.schedule.Create(ctx, user, task)
	case "/tarefas/encerrar":
		var closure agenda.SeriesClosure
		if err := readObject(w, r, 8192, &closure); err != nil {
			return nil, err
		}
		return a.schedule.CloseSeries(ctx, user, closure)
	case "/ocorrencias":
		var action agenda.Action
		if err := readObject(w, r, 8192, &action); err != nil {
			return nil, err
		}
		return a.schedule.Change(ctx, user, action)
	case "/atividades":
		if r.Method != http.MethodPost {
			q := r.URL.Query()
			return a.routine.History(ctx, user, q.Get("cao"), q.Get("antes"))
		}
		var batch rotina.Request
		if err := readObject(w, r, 128<<10, &batch); err != nil {
			return nil, err
		}
		return a.routine.Register(ctx, user, batch)
	case "/caes":
		var photo multipart.File
		if r.MultipartForm != nil {
			files := r.MultipartForm.File["foto"]
			if len(files) > 1 || len(files) == 1 && files[0].Size > caes.MaxPhoto {
				return nil, caes.InvalidPhoto
			}
			if len(files) == 1 {
				photo, err = files[0].Open()
				if err != nil {
					return nil, err
				}
				defer photo.Close()
			}
		}
		profile := caes.Profile{Breed: p["raca"], Sex: p["sexo"], Neutered: p["castrado"], Allergies: p["alergias"], Conditions: p["condicoes"], Diet: p["restricoes"], Notes: p["notas"]}
		return nil, a.dogs.Create(ctx, user, p["familia"], p["chave"], p["nome"], p["nascimento"], profile, photo)
	case "/pesagens":
		return nil, a.dogs.Weigh(ctx, user, p["cao"], p["chave"], p["data"], p["peso"])
	case "/hoje":
		return a.loadHome(ctx, user)
	case "/familias":
		// A tela anterior ainda envia o valor inicial.
		if zone, sent := p["fuso"]; sent && zone != familia.InitialZone {
			return nil, validacao.New("fuso", "fuso_invalido", "Use America/Sao_Paulo para criar a família. O fuso pode ser alterado após o cadastro.")
		}
		group, err := s.Create(ctx, user, p["nome"])
		return map[string]any{"ok": true, "familia": group}, err
	case "/familias/fuso":
		var change familia.ZoneChange
		if err := readObject(w, r, 8192, &change); err != nil {
			return nil, err
		}
		return s.ChangeZone(ctx, user, change)
	case "/convidar":
		token, err := s.Invite(ctx, user, p["familia"])
		return map[string]string{"convite": token}, err
	case "/conferir":
		name, err := s.Preview(ctx, user, p["convite"])
		return map[string]string{"nome": name}, err
	case "/aceitar":
		group, err := s.Accept(ctx, user, p["convite"])
		return map[string]any{"ok": true, "familia": group}, err
	}
	return nil, familia.Unavailable
}
