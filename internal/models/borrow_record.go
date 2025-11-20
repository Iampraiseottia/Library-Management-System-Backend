package models

import "time"

type BorrowRecord struct {
    ID          int       `json:"id"`
    BookID      int       `json:"book_id"`
    BorrowerID  int       `json:"borrower_id"`
    BorrowDate  time.Time `json:"borrow_date"`
    DueDate     time.Time `json:"due_date"`
    ReturnDate  *time.Time `json:"return_date"`
    Status      string    `json:"status"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
    
    BookTitle     string `json:"book_title,omitempty"`
    BookAuthor    string `json:"book_author,omitempty"`
    BorrowerName  string `json:"borrower_name,omitempty"`
    BorrowerPhone string `json:"borrower_phone,omitempty"`
}

type BorrowRequest struct {
    BookID     int    `json:"book_id" validate:"required"`
    BorrowerID int    `json:"borrower_id" validate:"required"`
    DueDate    string `json:"due_date" validate:"required"`
}

type OverdueRecord struct {
    BorrowRecord
    DaysOverdue int `json:"days_overdue"`
}