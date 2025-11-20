package handlers

import (
	"log"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/yourusername/library-backend/internal/models"
	"github.com/yourusername/library-backend/internal/repository"
)

type BorrowerHandler struct {
    repo *repository.BorrowerRepository
}

func NewBorrowerHandler(repo *repository.BorrowerRepository) *BorrowerHandler {
    return &BorrowerHandler{repo: repo}
}

func (h *BorrowerHandler) Create(c echo.Context) error {
    var req models.BorrowerCreateRequest
    if err := c.Bind(&req); err != nil {
        log.Printf("Bind error: %v", err)
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
    }
    
    if req.Name == "" || req.Phone == "" {
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name and phone are required"})
    }
    
    borrower, err := h.repo.Create(&req)
    if err != nil {
        log.Printf("Create borrower error: %v", err)
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to create borrower"})
    }
    
    return c.JSON(http.StatusCreated, borrower)
}

func (h *BorrowerHandler) GetAll(c echo.Context) error {
    search := c.QueryParam("search")
    log.Printf("GetAll borrowers with search: '%s'", search)
    
    borrowers, err := h.repo.GetAll(search)
    if err != nil {
        log.Printf("GetAll borrowers error: %v", err)
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch borrowers"})
    }
    
    if borrowers == nil {
        borrowers = []models.Borrower{}
    }
    
    log.Printf("Returning %d borrowers", len(borrowers))
    return c.JSON(http.StatusOK, borrowers)
}

func (h *BorrowerHandler) GetByID(c echo.Context) error {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid borrower ID"})
    }
    
    borrower, err := h.repo.GetByID(id)
    if err != nil {
        log.Printf("GetByID borrower error: %v", err)
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch borrower"})
    }
    
    if borrower == nil {
        return c.JSON(http.StatusNotFound, map[string]string{"error": "Borrower not found"})
    }
    
    return c.JSON(http.StatusOK, borrower)
}