package main

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	_ "github.com/yourusername/library-backend/docs"
	"github.com/yourusername/library-backend/internal/config"
	"github.com/yourusername/library-backend/internal/database"
	"github.com/yourusername/library-backend/internal/handlers"
	customMiddleware "github.com/yourusername/library-backend/internal/middleware"
	"github.com/yourusername/library-backend/internal/models"
	"github.com/yourusername/library-backend/internal/repository"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// @title Library Management System API
// @version 1.0.0
// @description REST API for managing books, borrowers, and borrow records.
// @host localhost:8080
// @BasePath /

func main() {
    // LoAd configuration
    cfg, err := config.Load()
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }
    
    // Connect to dAtabase
    db, err := database.Connect(cfg.DatabaseURL)
    if err != nil {
        log.Fatalf("Failed to connect to database: %v", err)
    }
    defer db.Close()
    
    bookRepo := repository.NewBookRepository(db)
    borrowerRepo := repository.NewBorrowerRepository(db)
    borrowRepo := repository.NewBorrowRepository(db)
    
    bookHandler := handlers.NewBookHandler(bookRepo)
    borrowerHandler := handlers.NewBorrowerHandler(borrowerRepo)
    borrowHandler := handlers.NewBorrowHandler(borrowRepo, bookRepo, borrowerRepo)
    
    e := echo.New()
    
    // Middleware
    e.Use(middleware.Logger())
    e.Use(middleware.Recover())
    e.Use(customMiddleware.CORS())
    
    // Routes
    api := e.Group("/api")
    
    api.POST("/books", bookHandler.Create)
    api.GET("/books", bookHandler.GetAll)
    api.GET("/books/:id", bookHandler.GetByID)
    api.PUT("/books/:id", bookHandler.Update)
    api.DELETE("/books/:id", bookHandler.Delete)
    
    api.POST("/borrowers", borrowerHandler.Create)
    api.GET("/borrowers", borrowerHandler.GetAll)
    api.GET("/borrowers/:id", borrowerHandler.GetByID)
    
    api.POST("/borrows", borrowHandler.Create)
    api.GET("/borrows", borrowHandler.GetAll)
    api.PUT("/borrows/:id/return", borrowHandler.Return)
    api.GET("/borrows/overdue", borrowHandler.GetOverdue)
    api.GET("/borrows/history/:borrowerId", borrowHandler.GetHistory)

    e.GET("/swagger/*", echoSwagger.WrapHandler)

    // Chexck Health 
    e.GET("/health", healthHandler)

    log.Printf("Swagger UI available at http://localhost:%s/swagger/index.html", cfg.Port)

    // Starting my server
    log.Printf("ðŸš€ Server starting on port %s", cfg.Port)
    if err := e.Start(":" + cfg.Port); err != nil {
        log.Fatalf("Failed to start server: %v", err)
    }
}

// Health godoc
// @Summary Health check
// @Tags Health
// @Produce json
// @Success 200 {object} models.HealthResponse
// @Router /health [get]
func healthHandler(c echo.Context) error {
	return c.JSON(http.StatusOK, models.HealthResponse{Status: "ok"})
}
