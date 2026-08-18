package repository

import (
	"bookapi/internal/model"
	"errors"
	"strconv"
	"sync"
)

var ErrNotFound = errors.New("book not found")

// BookRepository adalah KONTRAK, bukan implementasi.
// Siapapun/apapun yang punya kelima method ini otomatis
// "memenuhi" interface ini — nggak perlu deklarasi eksplisit
// "class X implements BookRepository" kayak di Java/TypeScript.
type BookRepository interface {
	GetAll() ([]model.Book, error)
	GetByID(id string) (model.Book, error)
	Create(b model.Book) (model.Book,error)
	Update(id string, b model.Book) (model.Book, error)
	Delete(id string) error
}

// InMemoryBookRepository adalah SALAH SATU implementasi dari
// interface BookRepository di atas. Namanya sengaja diganti dari
// "BookRepository" jadi "InMemoryBookRepository" biar jelas ini
// implementasi spesifik, bukan kontraknya.
type InMemoryBookRepository struct {
	mu     sync.RWMutex
	books  map[string]model.Book
	nextID int
}

func NewInMemoryBookRepository() *InMemoryBookRepository {
	return &InMemoryBookRepository{
		books: map[string]model.Book{
			"1": {ID: "1", Title: "Laut Bercerita", Author: "Leila S. Chudori", Year: 2017, Price: 95000},
			"2": {ID: "2", Title: "Bumi Manusia", Author: "Pramoedya Ananta Toer", Year: 1980, Price: 85000},
		},
		nextID: 3,
	}
}

// Method-method di bawah ini "menempel" ke *InMemoryBookRepository lewat
// receiver (r *InMemoryBookRepository). Ini cara Go bikin sesuatu yang
// mirip "method di dalam class" — tapi function-nya tetap
// dideklarasi terpisah, bukan di dalam struct.
func (r *InMemoryBookRepository) GetAll() ([]model.Book,error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]model.Book, 0, len(r.books))
	for _, b := range r.books {
		result = append(result, b)
	}
	return result, nil
}

func (r *InMemoryBookRepository) GetByID(id string) (model.Book, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	b, ok := r.books[id]
	if !ok {
		return model.Book{}, ErrNotFound
	}
	return b, nil
}

func (r *InMemoryBookRepository) Create(b model.Book) (model.Book,error) {
	r.mu.Lock()
	defer r.mu.Unlock()	

	b.ID = strconv.Itoa(r.nextID)
	r.books[b.ID] = b
	r.nextID++
	return b, nil
}

func (r *InMemoryBookRepository) Update(id string, b model.Book) (model.Book, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.books[id]; !ok {
		return model.Book{}, ErrNotFound
	}

	b.ID = id
	r.books[id] = b
	return b, nil
}

func (r *InMemoryBookRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.books[id]; !ok {
		return ErrNotFound
	}
	
	delete(r.books, id)
	return nil
}