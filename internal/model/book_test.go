package model

import "testing"

func TestBookValidate(t *testing.T) {
	book := Book{Title: "Laut Bercerita", Price: 95000}
	err := book.Validate()

	if err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

func TestBookValidate_EmptyTitle(t *testing.T) {
	book := Book{Title: "", Price: 95000}
	err := book.Validate()
	if err == nil {
		t.Error("expected error for empty title, got nil")
	}
}

func TestBookValidate_NegativePrice(t *testing.T) {
	book := Book{Title: "Laut Bercerita", Price: -100}
	err := book.Validate()

	if err == nil {
		t.Errorf("expected error for negative price, got nil")
	}
}