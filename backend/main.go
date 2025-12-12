package main

import (
	"github.com/prabaltripathiofficial/library-backend/adapter"
	"github.com/prabaltripathiofficial/library-backend/core"
	"gorm.io/gorm"
	"gorm.io/driver/sqlite"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)


func main() {
	db, _ := gorm.Open(sqlite.Open("library.db"), &gorm.Config{})
	db.AutoMigrate(&core.Book{})

	var count int64
	db.Model(&core.Book{}).Count(&count)
	if count == 0 {
		db.Create(&core.Book{Title: "ABCD", Stock : 5})
		db.Create(&core.Book{Title: "Harry Potter", Stock : 0})
	}

	repo := adapter.NewGormStore(db)
	service := core.NewBookService(repo)
	handler := adapter.NewHttpHanlder(service)

	r := gin.Default()
	r.Use(cors.Default())

	r.GET("/books", handler.ListBooks)
	r.POST("/books/:id/borrow", handler.Borrow)

	r.Run(":8080")
}