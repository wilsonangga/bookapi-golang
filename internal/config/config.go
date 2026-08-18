package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config isinya semua nilai konfigurasi aplikasi, dikumpulin
// jadi satu struct biar gampang di-pass ke bagian lain yang butuh.
type Config struct {
	DatabaseURL string
	Port string
	JWTSecret string
}

// Load baca file .env (kalau ada), lalu ambil semua nilai
// environment variable yang dibutuhkan aplikasi.
func Load() (*Config, error) {
	// godotenv.Load() baca file .env dan set ke environment variable.
	// Kalau file .env nggak ada (misal di production, yang biasanya
	// env var di-set langsung lewat sistem, bukan file), ini nggak
	// dianggap error fatal - makanya err-nya sengaja diabaikan di sini.
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is not set")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // default value kalau nggak di-set
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET environment variable is not set")
	}

	return &Config{
		DatabaseURL: dbURL,
		Port:        port,
		JWTSecret:  jwtSecret,
	}, nil
}