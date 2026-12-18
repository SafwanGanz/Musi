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

	"github.com/SafwanGanz/Musi/internal/app"
	"github.com/SafwanGanz/Musi/internal/bot"
	"github.com/SafwanGanz/Musi/internal/config"
	"github.com/SafwanGanz/Musi/internal/mtproto"
	"github.com/SafwanGanz/Musi/internal/storage"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration error", "error", err)
		os.Exit(1)
	}
	voiceEngine, err := mtproto.NewVoiceEngine()
	if err != nil {
		slog.Error("voice engine error", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := voiceEngine.Close(); err != nil {
			slog.Error("close voice engine", "error", err)
		}
	}()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := os.MkdirAll(cfg.DownloadDirectory, 0700); err != nil {
		slog.Error("create data directory", "error", err)
		os.Exit(1)
	}
	db, err := storage.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database error", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		slog.Error("database migration", "error", err)
		os.Exit(1)
	}

	engine := app.NewEngine(cfg.DownloadDirectory)
	userbot := mtproto.NewUserbot(
		cfg.APIID, cfg.APIHash, cfg.Phone, cfg.Password, cfg.SessionPath, voiceEngine,
	)
	companion := bot.New(cfg.BotToken, engine, userbot, cfg.OwnerIDs)
	go func() {
		if err := companion.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			slog.Error("companion bot stopped", "error", err)
		}
	}()

	go func() {
		if err := userbot.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			slog.Error("MTProto userbot stopped", "error", err)
		}
	}()

	server := &http.Server{Addr: cfg.HTTPAddr, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok"))
			return
		}
		http.NotFound(w, r)
	})}
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("HTTP server stopped", "error", err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
	_ = engine.Cleanup()
	slog.Info("Musi stopped")
}
