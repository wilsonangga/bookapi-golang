package repository

import (
	"bookapi/internal/model"
	"database/sql"
	"fmt"
	"strconv"
)

// PostgresBookRepository adalah implementasi BookRepository yang
// nyimpen data ke PostgreSQL, lewat *sql.DB (connection pool).
type PostgresBookRepository struct {
	db *sql.DB
}

func NewPostgresBookRepository(db *sql.DB) *PostgresBookRepository {
	return &PostgresBookRepository{db: db}
}

func (r *PostgresBookRepository) GetAll() ([]model.Book,error) {
	rows, err := r.db.Query("SELECT id, title, author,  year, price FROM books")
	if err != nil {
		return nil, fmt.Errorf("Failed to query books: %w", err)
	}
	defer rows.Close()

	var books []model.Book
	for rows.Next(){
		var b model.Book
		var id int
		if err:=rows.Scan(&id, &b.Title, &b.Author, &b.Year, &b.Price); err != nil{
			return nil, fmt.Errorf("Failed to scan row: %w", err)
		}

		b.ID = strconv.Itoa(id)
		books = append(books, b)
	}
	

	// rows.Err() cek apakah ada error yang kejadian SELAMA iterasi
	// (bukan pas Query() awal) - misal koneksi putus di tengah jalan.
	if err:= rows.Err(); err != nil {
		return nil, fmt.Errorf("Failed when iterating rows: %w", err)
	}

	return books,nil
}

func (r *PostgresBookRepository) GetByID(id string) (model.Book, error) {
	var b model.Book
	var dbID int
	err := r.db.QueryRow(
		"SELECT id, title, author, year, price FROM books WHERE id = $1", id,
	).Scan(&dbID, &b.Title, &b.Author, &b.Year, &b.Price)

	if err == sql.ErrNoRows {
		return model.Book{}, ErrNotFound
	}
	if err != nil {
		return model.Book{}, fmt.Errorf("gagal query buku: %w", err)
	}

	b.ID = fmt.Sprintf("%d", dbID)
	return b, nil
}

func (r *PostgresBookRepository) Create(b model.Book) (model.Book,error) {
	var newID int
	err := r.db.QueryRow(
		"INSERT INTO books (title, author, year, price) VALUES ($1, $2, $3, $4) RETURNING id",
		b.Title, b.Author, b.Year, b.Price,
	).Scan(&newID)

	if err != nil {
		return model.Book{}, fmt.Errorf("Failed to insert book: %w", err)
	}

	b.ID = fmt.Sprintf("%d", newID)
	return b, nil
}

func (r *PostgresBookRepository) Update(id string, b model.Book) (model.Book, error) {
	result, err := r.db.Exec(
		"UPDATE books SET title = $1, author = $2, year = $3, price = $4 WHERE id = $5",
		b.Title, b.Author, b.Year, b.Price, id,
	)
	if err != nil {
		return model.Book{}, fmt.Errorf("gagal update buku: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return model.Book{}, ErrNotFound
	}

	b.ID = id
	return b, nil
}

func (r *PostgresBookRepository) Delete(id string) error {
	result, err := r.db.Exec("DELETE FROM books WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("gagal hapus buku: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}