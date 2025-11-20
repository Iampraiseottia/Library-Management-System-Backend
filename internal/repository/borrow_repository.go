package repository

import (
	"database/sql"

	"github.com/yourusername/library-backend/internal/models"
)

type BorrowRepository struct {
    db *sql.DB
}

func NewBorrowRepository(db *sql.DB) *BorrowRepository {
    return &BorrowRepository{db: db}
}

func (r *BorrowRepository) Create(borrow *models.BorrowRequest) (*models.BorrowRecord, error) {
    var result models.BorrowRecord
    
    err := r.db.QueryRow(`
        INSERT INTO borrow_records (book_id, borrower_id, due_date)
        VALUES ($1, $2, $3)
        RETURNING id, book_id, borrower_id, borrow_date, due_date, return_date, status, created_at, updated_at
    `, borrow.BookID, borrow.BorrowerID, borrow.DueDate).Scan(
        &result.ID, &result.BookID, &result.BorrowerID, &result.BorrowDate,
        &result.DueDate, &result.ReturnDate, &result.Status, &result.CreatedAt, &result.UpdatedAt,
    )
    
    return &result, err
}

func (r *BorrowRepository) GetAll() ([]models.BorrowRecord, error) {
    query := `
        SELECT 
            br.id, br.book_id, br.borrower_id, br.borrow_date, br.due_date, 
            br.return_date, br.status, br.created_at, br.updated_at,
            b.title, b.author, bw.name, bw.phone
        FROM borrow_records br
        JOIN books b ON br.book_id = b.id
        JOIN borrowers bw ON br.borrower_id = bw.id
        WHERE br.status = 'borrowed'
        ORDER BY br.borrow_date DESC
    `
    
    rows, err := r.db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    records := make([]models.BorrowRecord, 0)
    for rows.Next() {
        var record models.BorrowRecord
        err := rows.Scan(
            &record.ID, &record.BookID, &record.BorrowerID, &record.BorrowDate,
            &record.DueDate, &record.ReturnDate, &record.Status, &record.CreatedAt, &record.UpdatedAt,
            &record.BookTitle, &record.BookAuthor, &record.BorrowerName, &record.BorrowerPhone,
        )
        if err != nil {
            return nil, err
        }
        records = append(records, record)
    }
    
    return records, nil
}

func (r *BorrowRepository) GetOverdue() ([]models.OverdueRecord, error) {
    query := `
        SELECT 
            br.id, br.book_id, br.borrower_id, br.borrow_date, br.due_date, 
            br.return_date, br.status, br.created_at, br.updated_at,
            b.title, b.author, bw.name, bw.phone,
            CURRENT_DATE - br.due_date as days_overdue
        FROM borrow_records br
        JOIN books b ON br.book_id = b.id
        JOIN borrowers bw ON br.borrower_id = bw.id
        WHERE br.status = 'borrowed' AND br.due_date < CURRENT_DATE
        ORDER BY days_overdue DESC
    `
    
    rows, err := r.db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    records := make([]models.OverdueRecord, 0)
    for rows.Next() {
        var record models.OverdueRecord
        err := rows.Scan(
            &record.ID, &record.BookID, &record.BorrowerID, &record.BorrowDate,
            &record.DueDate, &record.ReturnDate, &record.Status, &record.CreatedAt, &record.UpdatedAt,
            &record.BookTitle, &record.BookAuthor, &record.BorrowerName, &record.BorrowerPhone,
            &record.DaysOverdue,
        )
        if err != nil {
            return nil, err
        }
        records = append(records, record)
    }
    
    return records, nil
}

func (r *BorrowRepository) GetHistory(borrowerID int) ([]models.BorrowRecord, error) {
    query := `
        SELECT 
            br.id, br.book_id, br.borrower_id, br.borrow_date, br.due_date, 
            br.return_date, br.status, br.created_at, br.updated_at,
            b.title, b.author
        FROM borrow_records br
        JOIN books b ON br.book_id = b.id
        WHERE br.borrower_id = $1
        ORDER BY br.borrow_date DESC
    `
    
    rows, err := r.db.Query(query, borrowerID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    records := make([]models.BorrowRecord, 0)
    for rows.Next() {
        var record models.BorrowRecord
        err := rows.Scan(
            &record.ID, &record.BookID, &record.BorrowerID, &record.BorrowDate,
            &record.DueDate, &record.ReturnDate, &record.Status, &record.CreatedAt, &record.UpdatedAt,
            &record.BookTitle, &record.BookAuthor,
        )
        if err != nil {
            return nil, err
        }
        records = append(records, record)
    }
    
    return records, nil
}

func (r *BorrowRepository) Return(id int) error {
    _, err := r.db.Exec(`
        UPDATE borrow_records
        SET return_date = CURRENT_DATE, status = 'returned', updated_at = CURRENT_TIMESTAMP
        WHERE id = $1 AND status = 'borrowed'
    `, id)
    return err
}

