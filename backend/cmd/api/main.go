// Comando api: servidor HTTP de MONIQ.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	_ "time/tzdata" // zona horaria embebida (Windows/contenedores sin tzdata)

	"github.com/moniq/api/internal/auth"
	"github.com/moniq/api/internal/config"
	"github.com/moniq/api/internal/handlers"
	"github.com/moniq/api/internal/mailer"
	"github.com/moniq/api/internal/store"
)

func main() {
	_ = godotenv.Load() // opcional: en producción las variables vienen del entorno
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuración inválida", "err", err)
		os.Exit(1)
	}
	level := slog.LevelInfo
	if !cfg.IsProd() {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := store.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("no se pudo conectar a la base de datos", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	st := store.New(pool, cfg.Timezone)

	if cfg.SeedDemo {
		hash, err := auth.HashPassword("Demo2026")
		if err == nil {
			err = st.EnsureDemoUser(ctx, "demo@economicbalance.pe", "Camila Torres", hash)
		}
		if err != nil {
			slog.Error("no se pudo crear el usuario demo (¿aplicaste database/001_schema.sql?)", "err", err)
			os.Exit(1)
		}
		slog.Info("usuario demo listo", "email", "demo@economicbalance.pe")
	}

	srv := handlers.New(cfg, st, auth.NewManager(cfg.JWTSecret, cfg.JWTIssuer),
		mailer.New(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPFrom))
	httpSrv := &http.Server{
		Addr: ":" + cfg.Port, Handler: srv.Routes(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
		MaxHeaderBytes: 1 << 16,
	}

	go func() {
		slog.Info("MONIQ API escuchando", "addr", httpSrv.Addr, "env", cfg.AppEnv)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("servidor detenido", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdown)
	slog.Info("servidor apagado")
}
