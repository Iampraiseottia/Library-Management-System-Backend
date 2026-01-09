
package handlers

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/yourusername/library-backend/internal/models"
	"github.com/yourusername/library-backend/internal/repository"
)

type BorrowHandler struct {
    borrowRepo   *repository.BorrowRepository
    bookRepo     *repository.BookRepository
    borrowerRepo *repository.BorrowerRepository
}

func NewBorrowHandler(borrowRepo *repository.BorrowRepository, bookRepo *repository.BookRepository, borrowerRepo *repository.BorrowerRepository) *BorrowHandler {
    return &BorrowHandler{
        borrowRepo:   borrowRepo,
        bookRepo:     bookRepo,
        borrowerRepo: borrowerRepo,
    }
}

// Create godoc
// @Summary Create a borrow record
// @Tags Borrows
// @Accept json
// @Produce json
// @Param request body models.BorrowRequest true "Borrow request"
// @Success 201 {object} models.BorrowRecord
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/borrows [post]
func (h *BorrowHandler) Create(c echo.Context) error {
    var req models.BorrowRequest
    if err := c.Bind(&req); err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
    }
    
    // Validate book exists and is available
    book, err := h.bookRepo.GetByID(req.BookID)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to check book availability"})
    }
    if book == nil {
        return c.JSON(http.StatusNotFound, map[string]string{"error": "Book not found"})
    }
    if book.AvailableCopies <= 0 {
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "Book is not available for borrowing"})
    }
    
    // Validate borrower exists
    borrower, err := h.borrowerRepo.GetByID(req.BorrowerID)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to check borrower"})
    }
    if borrower == nil {
        return c.JSON(http.StatusNotFound, map[string]string{"error": "Borrower not found"})
    }
    
    // Create borrow record
    record, err := h.borrowRepo.Create(&req)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to create borrow record"})
    }
    
    // Update book availability
    if err := h.bookRepo.UpdateAvailability(req.BookID, -1); err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update book availability"})
    }
    
    // Add book and borrower info to response
    record.BookTitle = book.Title
    record.BookAuthor = book.Author
    record.BorrowerName = borrower.Name
    record.BorrowerPhone = borrower.Phone
    
    return c.JSON(http.StatusCreated, record)
}

// GetAll godoc
// @Summary List active borrow records
// @Tags Borrows
// @Produce json
// @Success 200 {array} models.BorrowRecord
// @Failure 500 {object} models.ErrorResponse
// @Router /api/borrows [get]
func (h *BorrowHandler) GetAll(c echo.Context) error {
    records, err := h.borrowRepo.GetAll()
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch borrow records"})
    }
    
    return c.JSON(http.StatusOK, records)
}

// Return godoc
// @Summary Return a borrowed book
// @Tags Borrows
// @Produce json
// @Param id path int true "Borrow record ID"
// @Success 200 {object} models.MessageResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/borrows/{id}/return [put]
func (h *BorrowHandler) Return(c echo.Context) error {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid borrow record ID"})
    }
    
    // Get borrow record to find book ID
    records, err := h.borrowRepo.GetAll()
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to process return"})
    }
    
    var bookID int
    found := false
    for _, record := range records {
        if record.ID == id {
            bookID = record.BookID
            found = true
            break
        }
    }
    
    if !found {
        return c.JSON(http.StatusNotFound, map[string]string{"error": "Borrow record not found or already returned"})
    }
    
    // Mark as returned
    if err := h.borrowRepo.Return(id); err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to process return"})
    }
    
    // Update book availability
    if err := h.bookRepo.UpdateAvailability(bookID, 1); err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update book availability"})
    }
    
    return c.JSON(http.StatusOK, map[string]string{"message": "Book returned successfully"})
}

// GetOverdue godoc
// @Summary List overdue borrow records
// @Tags Borrows
// @Produce json
// @Success 200 {array} models.OverdueRecord
// @Failure 500 {object} models.ErrorResponse
// @Router /api/borrows/overdue [get]
func (h *BorrowHandler) GetOverdue(c echo.Context) error {
    records, err := h.borrowRepo.GetOverdue()
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch overdue records"})
    }
    
    return c.JSON(http.StatusOK, records)
}

// GetHistory godoc
// @Summary Borrow history for a borrower
// @Tags Borrows
// @Produce json
// @Param borrowerId path int true "Borrower ID"
// @Success 200 {array} models.BorrowRecord
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/borrows/history/{borrowerId} [get]
func (h *BorrowHandler) GetHistory(c echo.Context) error {
    id, err := strconv.Atoi(c.Param("borrowerId"))
    if err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid bOrrower ID"})
    }
    
    records, err := h.borrowRepo.GetHistory(id)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch history"})
    }
    
    return c.JSON(http.StatusOK, records)
}
