package adapter

import (
	"testing"

	"github.com/prabaltripathiofficial/library-backend/core"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)


func TestGormStore_Integration( t *testing.T){
	db, _ := gorm.Open(sqlite.Open(":memory"), &gorm.Config{})
	db.AutoMigrate(&core.Book{})
	store := NewGormStore(db)

	initialBook := &core.Book{ Title: "Int testing", Stock : 10}
	db.Create(initialBook)


	//GetBook

	fetchedBook, err := store.GetBook(initialBook.ID)
	if err != nil {
		t.Fatalf("failed to fetch Books: %v", err)
	}

	if fetchedBook.Title != "Int testing" {
		t.Errorf("Expected title was 'Integration testing', got '%s'", fetchedBook.Title)
	}

	// The integration of Get book, with r.first (SQLLITE MEthod to get the first occurence if the object with the id passed)

	//Update Book

	fetchedBook.Stock =5
	store.UpdateBook(fetchedBook)
	if err != nil {
		t.Fatalf("failed to update book")
	}

	var updateBook core.Book 
	db.First(&updateBook, initialBook.ID)
	if( updateBook.Stock != 5){
		t.Errorf("expected 5, got '%d'", updateBook.Stock)
	}
}
