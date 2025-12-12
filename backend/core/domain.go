package core

type Book struct {
	ID    uint   `json:"id"`
	Title string `json:"title"`
	Stock int    `json:"stock"`
}

type BookStore interface {
	GetBook(id uint) (*Book, error)
	UpdateBook(book *Book) error
	ListBooks() ([]Book, error)
}