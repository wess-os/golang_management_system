package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"github.com/wess-os/golang_management_system/internal/repository"
	"github.com/wess-os/golang_management_system/internal/usecase"

	deliveryHTTP "github.com/wess-os/golang_management_system/internal/delivery/http"
	customMiddleware "github.com/wess-os/golang_management_system/internal/delivery/http/middleware"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	// Connect to DB
	dbSource := os.Getenv("DB_SOURCE")
	pool, err := pgxpool.New(context.Background(), dbSource)
	if err != nil {
		log.Fatalf("Not possible to connect to the database: %v\n", err)
	}
	defer pool.Close()
	fmt.Println("Connected to database successfully!")

	store := repository.NewStore(pool)

	userUC := usecase.NewUserUseCase(store)
	userHandler := deliveryHTTP.NewUserHandler(userUC)
	productUC := usecase.NewProductUseCase(store)
	productHandler := deliveryHTTP.NewProductHandler(productUC)
	orderUC := usecase.NewOrderUseCase(store)
	orderHandler := deliveryHTTP.NewOrderHandler(orderUC)
	financeUC := usecase.NewFinanceUseCase(store)
	financeHandler := deliveryHTTP.NewFinanceHandler(financeUC)

	// Configure the router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("SYstem Operational and Connected to DB!"))
	})

	r.Post("/users", userHandler.Create)
	r.Post("/login", userHandler.Login)

	r.Route("/api", func(r chi.Router) {
		r.Use(customMiddleware.Auth)

		r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
			userID := r.Context().Value(customMiddleware.UserIDKey).(string)
			role := r.Context().Value(customMiddleware.UserRoleKey).(string)

			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(fmt.Sprintf(`{"message": "Access granted!", "user_id": "%s", "role": "%s"}`, userID, role)))
		})

		r.Post("/products", productHandler.Create)
		r.Get("/products", productHandler.List)
		r.Put("/products/{id}", productHandler.Update)
		r.Delete("/products/{id}", productHandler.Delete)

		r.Post("/orders", orderHandler.Create)

		r.Get("/finance", financeHandler.List)
	})

	// Innit the server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := fmt.Sprintf(":%s", port)
	fmt.Printf("Server running on %s\n", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Errr starting the server: %v", err)
	}
}
