// Command server runs the Janikoke Arcade portal.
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

	arcade "github.com/janikoke/arcade"
	"github.com/janikoke/arcade/internal/blog"
	"github.com/janikoke/arcade/internal/config"
	"github.com/janikoke/arcade/internal/games"
	"github.com/janikoke/arcade/internal/handlers"
	"github.com/janikoke/arcade/internal/middleware"
	"github.com/janikoke/arcade/internal/seo"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	if err := run(log); err != nil {
		log.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg := config.Load()

	cat, err := games.Load(arcade.DataFS, "data/games.json")
	if err != nil {
		return err
	}
	store, err := blog.Load(arcade.ContentFS, "content/blog")
	if err != nil {
		return err
	}

	log.Info("content loaded", "games", len(cat.All()), "posts", len(store.Published()))

	// CabalFS embeds the build under cabal/, so a request for /cabal/x maps
	// straight to cabal/x — the same prefix convention as StaticFS.
	app := handlers.New(cfg, cat, store, arcade.StaticFS, arcade.CabalFS, log)

	// Best-effort IndexNow ping on boot: fires on each deploy (when content can
	// change) so Bing/Yandex re-crawl quickly. Non-blocking; never fatal.
	if cfg.IndexNowKey != "" {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			seo.SubmitIndexNow(ctx, cfg, cat, store, log)
		}()
	}

	handler := middleware.Chain(
		app.Routes(),
		middleware.Recoverer(log),
		middleware.Logger(log),
		middleware.SecurityHeaders(cfg.AnalyticsID != ""),
	)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Graceful shutdown.
	errCh := make(chan error, 1)
	go func() {
		log.Info("server listening", "addr", cfg.Addr, "site", cfg.SiteURL, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		return err
	case <-stop:
		log.Info("shutting down")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(ctx)
	}
}
