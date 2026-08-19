package main

import (
	"log"
	"net/http"

	"bookapi/internal/config"
	"bookapi/internal/database"
	"bookapi/internal/handler"
	"bookapi/internal/middleware"
	"bookapi/internal/repository"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	db,err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Println("Connected to the database successfully")
	
	repo := repository.NewPostgresBookRepository(db)
	bookHandler := handler.NewBookHandler(repo)

	userRepo := repository.NewPostgresUserRepository(db)
	authHandler := handler.NewAuthHandler(userRepo, cfg.JWTSecret)

	authMiddleware := middleware.Auth(cfg.JWTSecret)

	// Login TIDAK di-protect - orang harus bisa akses ini buat DAPAT token.
	http.HandleFunc("/login", authHandler.Login)
	http.HandleFunc("/register", authHandler.Register)

	// Endpoint books DI-PROTECT - dibungkus authMiddleware.
	http.Handle("/books", authMiddleware(http.HandlerFunc(bookHandler.HandleBooks)))
	http.Handle("/books/", authMiddleware(http.HandlerFunc(bookHandler.HandleBookByID)))

	addr := ":" + cfg.Port
	log.Printf("server jalan di http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}