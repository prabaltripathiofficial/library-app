package adapter

import (
	"github.com/prabaltripathiofficial/library-backend/core"
	"gorm.io/gorm"
)


type GormStore struct {
	DB *gorm.DB
}

func NewGormStore(db *gorm.DB) *GormStore{
	return &GormStore{DB: db}
}

func(r *GormStore) GetBook(id uint) (*core.Book, error) {
	var book core.Book
	if err := r.DB.First(&book, id).Error;err !=nil{
		return nil, err
	}
	return &book, nil
}

func (r *GormStore) UpdateBook(book *core.Book) error {
	return r.DB.Save(book).Error
}

func (r *GormStore) ListBooks() ([]core.Book, error) {
	var books []core.Book
	if err := r.DB.Find(&books).Error; err!=nil {
		return nil, err
	}
	return books, nil
}

