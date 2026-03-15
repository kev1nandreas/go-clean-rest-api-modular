package entities

import (
	"strings"
	"time"
)

type Book struct {
	ID        string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Title     string    `gorm:"not null" json:"title"`
	Author    string    `gorm:"not null" json:"author"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateBookRequest struct {
	Title  string `json:"title" binding:"required"`
	Author string `json:"author" binding:"required"`
}

type UpdateBookRequest struct {
	Title  string `json:"title"`
	Author string `json:"author"`
}

func NewBook(input CreateBookRequest) *Book {
	return &Book{
		Title:  strings.TrimSpace(input.Title),
		Author: strings.TrimSpace(input.Author),
	}
}

func (b *Book) ApplyUpdate(input UpdateBookRequest) {
	if title := strings.TrimSpace(input.Title); title != "" {
		b.Title = title
	}

	if author := strings.TrimSpace(input.Author); author != "" {
		b.Author = author
	}
}
