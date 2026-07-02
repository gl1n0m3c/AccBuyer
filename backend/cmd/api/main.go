package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gl1n0m3c/accbuyer/internal/config"
	"github.com/gl1n0m3c/accbuyer/internal/db"
	"github.com/gl1n0m3c/accbuyer/internal/handlers"
	authmw "github.com/gl1n0m3c/accbuyer/internal/middleware"
	"github.com/gl1n0m3c/accbuyer/internal/seed"
	"github.com/gl1n0m3c/accbuyer/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool, cfg.MigrationsPath); err != nil {
		log.Fatal("migrate: ", err)
	}

	st := store.New(pool)
	if err := seed.Run(ctx, st); err != nil {
		log.Fatal("seed: ", err)
	}

	api := handlers.New(cfg, st)
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Logger, middleware.Recoverer)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/register", api.Register)
		r.Post("/auth/login", api.Login)
		r.Post("/auth/logout", api.Logout)

		r.Group(func(r chi.Router) {
			r.Use(authmw.Auth(st, "accbuyer_session"))
			r.Get("/me", api.Me)

			r.Get("/products", api.ListProducts)
			r.Post("/products", api.CreateProduct)
			r.Get("/products/stock-check", api.CheckStock)
			r.Get("/products/{id}", api.GetProduct)
			r.Put("/products/{id}", api.UpdateProduct)
			r.Delete("/products/{id}", api.DeleteProduct)

			r.Get("/purchases", api.ListPurchases)
			r.Post("/purchases", api.CreatePurchase)
			r.Get("/purchases/{id}", api.GetPurchase)
			r.Patch("/purchases/{id}/status", api.SetPurchaseStatus)
			r.Delete("/purchases/{id}", api.DeletePurchase)

			r.Get("/purchases/{id}/cart", api.GetMyCart)
			r.Put("/purchases/{id}/cart/items", api.SetCartItem)
			r.Delete("/purchases/{id}/cart/items/{productId}", api.RemoveCartItem)
		})
	})

	srv := &http.Server{Addr: cfg.Addr, Handler: r}
	go func() {
		log.Println("listening on", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
