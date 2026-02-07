package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"forge-basic-template/internal/domain/comment"
	"forge-basic-template/internal/domain/post"
	"forge-basic-template/internal/domain/tag"
	"forge-basic-template/internal/domain/user"
	"forge-basic-template/internal/handler"
	"forge-basic-template/internal/helpers/config"
	forgecsrf "github.com/devalexandre/forge-http/middleware/csrf"
	forgetemplate "github.com/devalexandre/forge-template"
	"github.com/devalexandre/forge-db/database/pgx"

	"github.com/alexedwards/scs/v2"
	"github.com/alexedwards/scs/pgxstore"
	pgxpool "github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)

	cfg := config.Load()
	ctx := context.Background()

	// Database (ksql via IDatabase)
	db, err := pgx.NewDatabase(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Run migrations
	pgx.RunMigrations(cfg.DatabaseURL)

	// pgxpool for session store (scs/pgxstore requires *pgxpool.Pool)
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to create pgx pool for sessions", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Session manager
	sm := scs.New()
	sm.Store = pgxstore.New(pool)
	sm.Lifetime = 24 * time.Hour
	sm.Cookie.Secure = cfg.Env == "production"
	sm.Cookie.HttpOnly = true
	sm.Cookie.SameSite = http.SameSiteLaxMode

	// Repositories (domain layer, injected with IDatabase)
	userRepo := user.NewRepository(db)
	postRepo := post.NewRepository(db)
	tagRepo := tag.NewRepository(db)
	commentRepo := comment.NewRepository(db)

	// Services (domain layer)
	authSvc := user.NewService(userRepo, sm)
	postSvc := post.NewService(postRepo, tagRepo)
	commentSvc := comment.NewService(commentRepo, postRepo)
	tagSvc := tag.NewService(tagRepo)

	// Template engine
	tmpl, err := forgetemplate.New(forgetemplate.Config{
		Dir: "web/templates",
		BeforeRender: func(r *http.Request, data map[string]any) {
			forgecsrf.InjectTemplateData(r, data)
		},
	})
	if err != nil {
		slog.Error("failed to parse templates", "error", err)
		os.Exit(1)
	}

	// Handler + routes
	h := handler.New(postSvc, authSvc, commentSvc, tagSvc, sm, tmpl)
	router := h.Routes(cfg)

	// Server
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  time.Minute,
	}

	// Graceful shutdown
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)

	go func() {
		slog.Info("starting server", "port", cfg.Port, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-done
	slog.Info("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(shutdownCtx)
}
