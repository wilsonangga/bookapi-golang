package database

import (
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib" // driver di-register lewat side-effect import
)

// Connect membuka koneksi ke PostgreSQL dan mengembalikan *sql.DB.
// *sql.DB bukan "satu koneksi" — dia itu CONNECTION POOL, ngatur
// banyak koneksi di belakang layar secara otomatis.
func Connect(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("Failed to open connection: %w", err)
	}
	
	if err :=db.Ping(); err !=nil{
		return nil, fmt.Errorf("Failed to ping database: %w", err)
	}

	return db, nil
}