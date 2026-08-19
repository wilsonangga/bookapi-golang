package model

import "errors"

type User struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
}

func ValidateCredentials(username, password string) error {
	if username == "" {
		return errors.New("username cannot be empty")
	}
	if len(password) < 6 {
		return errors.New("password must be at least 6 characters long")
	}
	return nil
}