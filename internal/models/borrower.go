package models

import "time"

type Borrower struct {
    ID        int       `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    Phone     string    `json:"phone"`
    Address   string    `json:"address"`
    StudentID string    `json:"student_id"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type BorrowerCreateRequest struct {
    Name      string `json:"name" validate:"required"`
    Email     string `json:"email"`
    Phone     string `json:"phone" validate:"required"`
    Address   string `json:"address"`
    StudentID string `json:"student_id"`
}