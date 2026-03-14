package postgres

import (
	"context"

	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/entities"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/repositories"
	"gorm.io/gorm"
)

type bookRepository struct {
	db *gorm.DB
}

func NewBookRepository(db *gorm.DB) repositories.BookRepository {
	return &bookRepository{db: db}
}

func (r *bookRepository) FindAll(_ context.Context, offset, limit int) ([]entities.Book, int64, error) {
	var books []entities.Book
	var total int64

	if err := r.db.Model(&entities.Book{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := r.db.Offset(offset).Limit(limit).Find(&books).Error; err != nil {
		return nil, 0, err
	}

	return books, total, nil
}

func (r *bookRepository) FindByID(_ context.Context, id string) (*entities.Book, error) {
	var book entities.Book
	if err := r.db.Where("id = ?", id).First(&book).Error; err != nil {
		return nil, err
	}
	return &book, nil
}

func (r *bookRepository) Create(_ context.Context, book *entities.Book) error {
	return r.db.Create(book).Error
}

func (r *bookRepository) Update(_ context.Context, book *entities.Book, input entities.UpdateBookRequest) error {
	return r.db.Model(book).Updates(entities.Book{Title: input.Title, Author: input.Author}).Error
}

func (r *bookRepository) Delete(_ context.Context, book *entities.Book) error {
	return r.db.Delete(book).Error
}
