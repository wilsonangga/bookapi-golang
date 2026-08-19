package repository

import (
	"bookapi/internal/model"
	"database/sql"
	"errors"
	"fmt"
)

var ErrUserExists = errors.New("Username already exist")

type UserRepository interface {
	Create(username, passwordHash string) (model.User, error)
	GetByUsername(username string) (model.User, error)
}

type PostgresUserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) Create(username, passwordHash string) (model.User, error) {
	var newID int
	err := r.db.QueryRow(
		"INSERT INTO users (username, password_hash) VALUES ($1, $2) RETURNING id",
		username, passwordHash,
	).Scan(&newID)

	if err != nil {
		return model.User{}, fmt.Errorf("Failed to create user: %w", err)
	}

	return model.User{
		ID:           fmt.Sprintf("%d", newID),
		Username:     username,
	}, nil
}

func (r *PostgresUserRepository) GetByUsername(username string) (model.User, error) {
	var u model.User
	var id int
	err := r.db.QueryRow("SELECT id, username, password_hash FROM users WHERE username = $1",username).Scan(&id, &u.Username, &u.PasswordHash)

	if err == sql.ErrNoRows {
		return model.User{}, ErrNotFound
	}

	if err != nil {
		return model.User{}, fmt.Errorf("Failed to query user: %w", err)
	}

	u.ID = fmt.Sprintf("%d", id)
	return u, nil
}