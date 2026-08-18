package handler

import (
	"bookapi/internal/model"
	"bookapi/internal/repository"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeBookRepository adalah implementasi PALSU dari interface
// repository.BookRepository, khusus dipakai buat testing.
// Dia "sah" sebagai BookRepository karena punya kelima method
// yang sama persis — inilah manfaat interface yang kita bahas kemarin.
type fakeBookRepository struct {
	books map[string]model.Book
	getAllErr error
}

func (f *fakeBookRepository) GetAll() ([]model.Book,error){
	result := make([]model.Book, 0, len(f.books))
	for _, book := range f.books {
		result = append(result, book)
	}
	return result,nil
}

func (f *fakeBookRepository) GetByID(id string) (model.Book, error) {
	b, ok := f.books[id]
	if !ok {
		return model.Book{}, repository.ErrNotFound
	}
	return b, nil
}

func (f *fakeBookRepository) Create(b model.Book) (model.Book, error) {
	b.ID = "fake-id"
	f.books[b.ID] = b
	return b, nil
}

func (f *fakeBookRepository) Update(id string, b model.Book) (model.Book, error) {
	if _, ok := f.books[id]; !ok {
		return model.Book{}, repository.ErrNotFound
	}
	b.ID = id
	f.books[id] = b
	return b, nil
}

func (f *fakeBookRepository) Delete(id string) error {
	if _, ok := f.books[id]; !ok {
		return repository.ErrNotFound
	}
	delete(f.books, id)
	return nil
}

func TestGetBookByID(t *testing.T) {
	// Arrange: siapin fake repo yang udah ada 1 buku
	fakeRepo := &fakeBookRepository{
		books: map[string]model.Book{
			"1": {ID: "1", Title: "Laut Bercerita", Author: "Leila S. Chudori"},
		},
	}
	h := NewBookHandler(fakeRepo)

	// httptest.NewRequest bikin *http.Request PALSU, tanpa perlu
	// server beneran nyala di port manapun.
	req := httptest.NewRequest(http.MethodGet, "/books/1", nil)

	// httptest.NewRecorder itu ResponseWriter PALSU yang nyimpen
	// apapun yang ditulis handler, biar bisa kita cek isinya.
	rec := httptest.NewRecorder()

	// Act: panggil handler-nya LANGSUNG, tanpa lewat network beneran.
	h.HandleBookByID(rec, req)

	// Assert: cek hasilnya
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var got model.Book
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if got.Title != "Laut Bercerita" {
		t.Errorf("expected title 'Laut Bercerita', got '%s'", got.Title)
	}
}

func TestGetBookByID_NotFound(t *testing.T) {
	fakeRepo := &fakeBookRepository{
		books: map[string]model.Book{}, // sengaja kosong
	}
	h := NewBookHandler(fakeRepo)

	req := httptest.NewRequest(http.MethodGet, "/books/999", nil)
	rec := httptest.NewRecorder()

	h.HandleBookByID(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rec.Code)
	}
}

func TestCreateBook(t *testing.T) {
	fakeRepo := &fakeBookRepository{
		books: map[string]model.Book{},
	}
	h := NewBookHandler(fakeRepo)

	req := httptest.NewRequest(http.MethodPost, "/books", strings.NewReader(`{"title":"Buku Baru","author":"X"}`))
	rec := httptest.NewRecorder()

	h.HandleBooks(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", rec.Code)
	}
}