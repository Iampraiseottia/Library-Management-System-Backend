package repository

import (
	"database/sql"

	"github.com/yourusername/library-backend/internal/models"
)

type BorrowerRepository struct {
    db *sql.DB
}

func NewBorrowerRepository(db *sql.DB) *BorrowerRepository {
    return &BorrowerRepository{db: db}
}

func (r *BorrowerRepository) Create(borrower *models.BorrowerCreateRequest) (*models.Borrower, error) {
    var result models.Borrower
    
    err := r.db.QueryRow(`
        INSERT INTO borrowers (name, email, phone, address, student_id)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id, name, COALESCE(email, ''), phone, COALESCE(address, ''), COALESCE(student_id, ''), created_at, updated_at
    `, borrower.Name, borrower.Email, borrower.Phone, borrower.Address, borrower.StudentID).Scan(
        &result.ID, &result.Name, &result.Email, &result.Phone,
        &result.Address, &result.StudentID, &result.CreatedAt, &result.UpdatedAt,
    )
    
    return &result, err
}

func (r *BorrowerRepository) GetAll(search string) ([]models.Borrower, error) {
    query := `
        SELECT id, name, COALESCE(email, ''), phone, COALESCE(address, ''), COALESCE(student_id, ''), created_at, updated_at
        FROM borrowers
        WHERE name ILIKE $1 OR phone ILIKE $1 OR COALESCE(email, '') ILIKE $1
        ORDER BY name ASC
    `
    
    rows, err := r.db.Query(query, "%"+search+"%")
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    borrowers := make([]models.Borrower, 0)
    for rows.Next() {
        var borrower models.Borrower
        err := rows.Scan(
            &borrower.ID, &borrower.Name, &borrower.Email, &borrower.Phone,
            &borrower.Address, &borrower.StudentID, &borrower.CreatedAt, &borrower.UpdatedAt,
        )
        if err != nil {
            return nil, err
        }
        borrowers = append(borrowers, borrower)
    }
    
    return borrowers, nil 
}

func (r *BorrowerRepository) GetByID(id int) (*models.Borrower, error) {
    var borrower models.Borrower
    err := r.db.QueryRow(`
        SELECT id, name, COALESCE(email, ''), phone, COALESCE(address, ''), COALESCE(student_id, ''), created_at, updated_at
        FROM borrowers WHERE id = $1
    `, id).Scan(
        &borrower.ID, &borrower.Name, &borrower.Email, &borrower.Phone,
        &borrower.Address, &borrower.StudentID, &borrower.CreatedAt, &borrower.UpdatedAt,
    )
    
    if err == sql.ErrNoRows {
        return nil, nil
    }
    return &borrower, err
}