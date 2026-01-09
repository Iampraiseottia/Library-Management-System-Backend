
package handlers

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/yourusername/library-backend/internal/models"
	"github.com/yourusername/library-backend/internal/repository"
)

type BookHandler struct {
    repo *repository.BookRepository
}

func NewBookHandler(repo *repository.BookRepository) *BookHandler {
    return &BookHandler{repo: repo}
}

// Create godoc
// @Summary Create a book
// @Tags Books
// @Accept json
// @Produce json
// @Param request body models.BookCreateRequest true "Book create request"
// @Success 201 {object} models.Book
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/books [post]
func (h *BookHandler) Create(c echo.Context) error {
    var req models.BookCreateRequest
    if err := c.Bind(&req); err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
    }
    
    if req.Title == "" || req.Author == "" || req.Category == "" {
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "Title, author, and category are required"})
    }
    
    book, err := h.repo.Create(&req)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to create book"})
    }
    
    return c.JSON(http.StatusCreated, book)
}

// GetAll godoc
// @Summary List books
// @Tags Books
// @Produce json
// @Param search query string false "Search by title or author"
// @Success 200 {array} models.Book
// @Failure 500 {object} models.ErrorResponse
// @Router /api/books [get]
func (h *BookHandler) GetAll(c echo.Context) error {
    search := c.QueryParam("search")
    books, err := h.repo.GetAll(search)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch books"})
    }
    
    // Ensure we always return an array
    if books == nil {
        books = []models.Book{}
    }
    
    return c.JSON(http.StatusOK, books)
}

// GetByID godoc
// @Summary Get a book by ID
// @Tags Books
// @Produce json
// @Param id path int true "Book ID"
// @Success 200 {object} models.Book
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/books/{id} [get]
func (h *BookHandler) GetByID(c echo.Context) error {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid book ID"})
    }
    
    book, err := h.repo.GetByID(id)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch book"})
    }
    
    if book == nil {
        return c.JSON(http.StatusNotFound, map[string]string{"error": "Book not found"})
    }
    
    return c.JSON(http.StatusOK, book)
}

// Update godoc
// @Summary Update a book
// @Tags Books
// @Accept json
// @Produce json
// @Param id path int true "Book ID"
// @Param request body models.BookUpdateRequest true "Book update request"
// @Success 200 {object} models.Book
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/books/{id} [put]
func (h *BookHandler) Update(c echo.Context) error {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid book ID"})
    }
    
    var req models.BookUpdateRequest
    if err := c.Bind(&req); err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
    }
    
    book, err := h.repo.Update(id, &req)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update book"})
    }
    
    return c.JSON(http.StatusOK, book)
}

// Delete godoc
// @Summary Delete a book
// @Tags Books
// @Produce json
// @Param id path int true "Book ID"
// @Success 200 {object} models.MessageResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/books/{id} [delete]
func (h *BookHandler) Delete(c echo.Context) error {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid book ID"})
    }
    
    err = h.repo.Delete(id)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to delete book"})
    }
    
    return c.JSON(http.StatusOK, map[string]string{"message": "Book deleted sUccessfully"})
}
