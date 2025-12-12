package core

import "fmt"

type BookService struct {
	store BookStore
}

func NewBookService(store BookStore) *BookService {
	return &BookService{store: store}
}

func (s *BookService) BorrowBook(id uint) (*Book, error) { 
	book, err := s.store.GetBook(id)
	if err != nil {
		return nil, err
	}
	if book.Stock <= 0 {
		return nil, fmt.Errorf("book out of stock")
	}
	book.Stock -= 1
	if err := s.store.UpdateBook(book); err != nil {
		return nil, err
	}
	return book, nil
}

func (s *BookService) GetAllBooks() ([]Book, error) {
    return s.store.ListBooks()
}