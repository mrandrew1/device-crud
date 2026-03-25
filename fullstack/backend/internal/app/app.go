package app

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullstack/backend/internal/httpapi"
	"fullstack/backend/internal/migrations"
	"fullstack/backend/internal/service"
	"fullstack/backend/internal/store"
)

type Config struct {
	HTTPAddr    string
	DatabaseURL string
}

type App struct {
	db *pgxpool.Pool
	h  http.Handler
}

func New(ctx context.Context, cfg Config) (*App, error) {
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, err
	}

	if err := migrations.Up(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}

	st := store.New(pool)
	svc := service.New(st)

	r := chi.NewRouter()
	r.Use(httpapi.RequestLogger(log.Default()))
	r.Use(httpapi.CORS())

	httpapi.RegisterRoutes(r, svc)

	return &App{
		db: pool,
		h:  r,
	}, nil
}

func (a *App) Handler() http.Handler { return a.h }

func (a *App) Close() error {
	if a.db == nil {
		return nil
	}
	a.db.Close()
	return nil
}

