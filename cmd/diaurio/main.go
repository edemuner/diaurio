package main

import (
	"bufio"
	"context"
	"database/sql"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/edemuner/diaurio/internal/agenda"
	"github.com/edemuner/diaurio/internal/avisos"
	"github.com/edemuner/diaurio/internal/familia"
	"github.com/edemuner/diaurio/internal/validacao"
	"github.com/edemuner/diaurio/internal/web"
	"github.com/edemuner/diaurio/migrations"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if failure := run(log); failure != "" {
		log.Error(failure)
		os.Exit(1)
	}
}

func run(log *slog.Logger) string {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return "DATABASE_URL ausente"
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		return "configuração do banco inválida"
	}
	defer db.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	start, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if db.PingContext(start) != nil {
		return "banco indisponível"
	}
	if migrations.Up(start, db) != nil {
		return "falha nas migrações"
	}
	log.Info("migrações aplicadas")
	if len(os.Args) > 1 {
		if len(os.Args) != 3 || os.Args[1] != "redefinir-senha" {
			return "uso: diaurio redefinir-senha EMAIL"
		}
		scanner := bufio.NewScanner(os.Stdin)
		if !scanner.Scan() {
			return "Informe a nova senha em uma linha pela entrada padrão."
		}
		if err := (familia.Service{DB: db}).Reset(ctx, os.Args[2], scanner.Text()); err != nil {
			if field, ok := err.(*validacao.Error); ok {
				return field.Message
			}
			if err == sql.ErrNoRows {
				return "Conta não encontrada. Confira o e-mail informado."
			}
			return "Não foi possível confirmar a redefinição. Confira o acesso antes de repetir."
		}
		log.Info("senha alterada e sessões encerradas")
		return ""
	}
	schedule := agenda.Service{DB: db}
	if schedule.Refill(start, time.Now()) != nil {
		return "falha ao repor a agenda"
	}
	go func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				if schedule.Refill(ctx, now) != nil && ctx.Err() == nil {
					log.Error("falha ao repor a agenda")
				}
			}
		}
	}()
	push, err := avisos.Configure(os.Getenv("VAPID_PRIVATE_KEY"), os.Getenv("VAPID_EMAIL"))
	if err != nil {
		return "configuração VAPID inválida"
	}
	if push.Public != "" {
		go (avisos.Queue{DB: db, Log: log, Send: push.Send}).Run(ctx)
	}
	server := &http.Server{
		BaseContext: func(net.Listener) context.Context { return ctx },
		Addr:        ":8080", Handler: web.WithPush(db, log, push.Public),
		ReadTimeout: 10 * time.Second, ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second,
		IdleTimeout: time.Minute, ErrorLog: slog.NewLogLogger(log.Handler(), slog.LevelError),
	}
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case <-done:
		return "falha no servidor HTTP"
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if server.Shutdown(shutdown) != nil {
			return "falha ao encerrar servidor HTTP"
		}
	}
	return ""
}
