package models

import "time"

type Book struct {
    ID              int       `json:"id"`
    Title           string    `json:"title"`
    Author          string    `json:"author"`
    Category        string    `json:"category"`
    PublishYear     int       `json:"publish_year"`
    TotalCopies     int       `json:"total_copies"`
    AvailableCopies int       `json:"available_copies"`
    Status          string    `json:"status"`
    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}

type BookCreateRequest struct {
    Title       string `json:"title" validate:"required"`
    Author      string `json:"author" validate:"required"`
    Category    string `json:"category" validate:"required"`
    PublishYear int    `json:"publish_year"`
    TotalCopies int    `json:"total_copies"`
}

type BookUpdateRequest struct {
    Title       string `json:"title"`
    Author      string `json:"author"`
    Category    string `json:"category"`
    PublishYear int    `json:"publish_year"`
    Status      string `json:"status"`
}