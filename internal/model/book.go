package model

import "errors"

type Book struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Author string  `json:"author"`
	Year   int     `json:"year"`
	Price  float64 `json:"price"`
}


func (b Book) Validate() error {
	if b.Title == "" {
		return errors.New("title cannot be empty")
	}
	if b.Price < 0 {
		return errors.New("price cannot be negative")
	}
	return nil
}