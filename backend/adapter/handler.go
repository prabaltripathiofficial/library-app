package adapter

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/prabaltripathiofficial/library-backend/core"
)

type HttpHanlder struct {
	service *core.BookService
}

func NewHttpHanlder(s *core.BookService) *HttpHanlder {
	return &HttpHanlder{service: s}
}

func (h *HttpHanlder) Borrow(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	_, err := h.service.BorrowBook(uint(id))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message" : "Book Borrowed successfully",
	})
}

func (h *HttpHanlder) ListBooks(c *gin.Context) {
	books, _ := h.service.GetAllBooks()
	c.JSON(http.StatusOK, books)
}

//prisma
//authentication- bcrypt
