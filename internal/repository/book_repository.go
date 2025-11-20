package repository

import (
	"database/sql"

	"github.com/yourusername/library-backend/internal/models"
)

type BookRepository struct {
    db *sql.DB
}

func NewBookRepository(db *sql.DB) *BookRepository {
    return &BookRepository{db: db}
}

func (r *BookRepository) Create(book *models.BookCreateRequest) (*models.Book, error) {
    var result models.Book
    copies := book.TotalCopies
    if copies == 0 {
        copies = 1
    }
    
    err := r.db.QueryRow(`
        INSERT INTO books (title, author, category, publish_year, total_copies, available_copies)
        VALUES ($1, $2, $3, $4, $5, $5)
        RETURNING id, title, author, category, publish_year, total_copies, available_copies, status, created_at, updated_at
    `, book.Title, book.Author, book.Category, book.PublishYear, copies).Scan(
        &result.ID, &result.Title, &result.Author, &result.Category,
        &result.PublishYear, &result.TotalCopies, &result.AvailableCopies,
        &result.Status, &result.CreatedAt, &result.UpdatedAt,
    )
    
    return &result, err
}

func (r *BookRepository) GetAll(search string) ([]models.Book, error) {
    query := `
        SELECT id, title, author, category, publish_year, total_copies, available_copies, status, created_at, updated_at
        FROM books
        WHERE title ILIKE $1 OR author ILIKE $1
        ORDER BY title ASC
    `
    
    rows, err := r.db.Query(query, "%"+search+"%")
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    books := make([]models.Book, 0)
    for rows.Next() {
        var book models.Book
        err := rows.Scan(
            &book.ID, &book.Title, &book.Author, &book.Category,
            &book.PublishYear, &book.TotalCopies, &book.AvailableCopies,
            &book.Status, &book.CreatedAt, &book.UpdatedAt,
        )
        if err != nil {
            return nil, err
        }
        books = append(books, book)
    }
    
    return books, nil
}

func (r *BookRepository) GetByID(id int) (*models.Book, error) {
    var book models.Book
    err := r.db.QueryRow(`
        SELECT id, title, author, category, publish_year, total_copies, available_copies, status, created_at, updated_at
        FROM books WHERE id = $1
    `, id).Scan(
        &book.ID, &book.Title, &book.Author, &book.Category,
        &book.PublishYear, &book.TotalCopies, &book.AvailableCopies,
        &book.Status, &book.CreatedAt, &book.UpdatedAt,
    )
    
    if err == sql.ErrNoRows {
        return nil, nil
    }
    return &book, err
}

func (r *BookRepository) Update(id int, book *models.BookUpdateRequest) (*models.Book, error) {
    var result models.Book
    err := r.db.QueryRow(`
        UPDATE books
        SET title = COALESCE(NULLIF($1, ''), title),
            author = COALESCE(NULLIF($2, ''), author),
            category = COALESCE(NULLIF($3, ''), category),
            publish_year = COALESCE(NULLIF($4, 0), publish_year),
            status = COALESCE(NULLIF($5, ''), status),
            updated_at = CURRENT_TIMESTAMP
        WHERE id = $6
        RETURNING id, title, author, category, publish_year, total_copies, available_copies, status, created_at, updated_at
    `, book.Title, book.Author, book.Category, book.PublishYear, book.Status, id).Scan(
        &result.ID, &result.Title, &result.Author, &result.Category,
        &result.PublishYear, &result.TotalCopies, &result.AvailableCopies,
        &result.Status, &result.CreatedAt, &result.UpdatedAt,
    )
    
    return &result, err
}

func (r *BookRepository) Delete(id int) error {
    result, err := r.db.Exec("DELETE FROM books WHERE id = $1", id)
    if err != nil {
        return err
    }
    
    rows, _ := result.RowsAffected()
    if rows == 0 {
        return sql.ErrNoRows
    }
    
    return nil
}

func (r *BookRepository) UpdateAvailability(bookID int, increment int) error {
    _, err := r.db.Exec(`
        UPDATE books
        SET available_copies = available_copies + $1,
            status = CASE 
                WHEN available_copies + $1 > 0 THEN 'available'
                ELSE 'borrowed'
            END
        WHERE id = $2
    `, increment, bookID)
    return err
}


