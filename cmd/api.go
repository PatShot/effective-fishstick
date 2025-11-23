package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	repo "github.com/patshot/go_api_prac/internal/adapters/postgresql/sqlc"
	"github.com/patshot/go_api_prac/internal/orders"
	"github.com/patshot/go_api_prac/internal/products"
)

func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	// Middlewares
	r.Use(middleware.RealIP)    // Needed for Rate Limiting
	r.Use(middleware.RequestID) // Rate Limiting, Analytics, Tracing
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Set timeout for GO context package
	// More than 60 seconds, it should stop processing
	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Working"))
	})

	// products
	productsService := products.NewService(repo.New(app.db))
	productsHandler := products.NewHandler(productsService)
	r.Get("/products", productsHandler.ListProducts)

	// products : FindProductById
	r.Get("/products/{id}", productsHandler.FindProductsById)

	// orders : PlaceOrder
	ordersService := orders.NewService(repo.New(app.db), app.db)
	ordersHandler := orders.NewHandler(ordersService)
	r.Post("/orders", ordersHandler.PlaceOrder)
	r.Get("/orders", ordersHandler.GetAllOrders)

	return r
}

// Run function
func (app *application) run(h http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	log.Printf("Server Started at %s", app.config.addr)

	return srv.ListenAndServe()
}

// application struct to mount and run
type application struct {
	config config
	// Database Associated
	db *pgx.Conn
}

type config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	dsn string
}
