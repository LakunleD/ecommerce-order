package main

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/LakunleD/ecommerce-order/internal/db/repo"
	"github.com/LakunleD/ecommerce-order/internal/products"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
)

type application struct {
	config config
	db     *pgx.Conn
}

type config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	dsn string
}

func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("welcome"))
	})

	productService := products.NewService(repo.New(app.db))
	productHandler := products.NewHandler((productService))
	r.Get("/products", productHandler.ListProducts)
	r.Get("/products/{id}", productHandler.ListProductById)

	return r
}

func (app *application) run(h http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	slog.Info("Server has started at address", "Address", app.config.addr)

	return srv.ListenAndServe()
}
