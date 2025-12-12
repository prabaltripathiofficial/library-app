package core

import "testing"


type Store struct {
	FakeBook *Book
}

func (s *Store) GetBook(id uint) (*Book, error) {
	return s.FakeBook, nil
}

func (s *Store) UpdateBook(book *Book) error {
	s.FakeBook = book
	return nil
}

func (s *Store) ListBooks() ([]Book, error) {
	return []Book{*s.FakeBook}, nil
}	


// STUBS FOR REAL DB FUNCTIONS, TESTS ALWAYS INTERACT WITH MOCKS/STUBS NOT EVER WITH REAL DB DEPENDENCIES

// ---Tests----

func TestBorrowBook_Success(t *testing.T) {
	initialBook := &Book{ID: 1, Title: "Go Programming", Stock: 3}
	store := &Store{FakeBook: initialBook}
	service := NewBookService(store)

	result, err := service.BorrowBook(1)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Stock != 2 {
		t.Errorf("expected stock to be 2, got %d", result.Stock)
	}
}

func TestBorrowBook_OutOfStock(t *testing.T) {
	initialBook := &Book{ID: 1, Title: "Go Programming", Stock: 0}
	store := &Store{FakeBook: initialBook}
	service := NewBookService(store)

	_, err := service.BorrowBook(1)

	if err == nil {
		t.Fatalf("expected error for out of stock, got none")
	}
	expectedErrMsg := "book out of stock"
	if err.Error() != expectedErrMsg {
		t.Errorf("expected error message '%s', got '%s'", expectedErrMsg, err.Error())
	}
}