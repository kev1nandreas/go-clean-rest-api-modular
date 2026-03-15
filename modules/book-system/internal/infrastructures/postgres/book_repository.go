package postgres

import (
	"context"
	stderrors "errors"
	"fmt"

	apperrors "github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/app/errors"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/entities"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/repositories"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/valueobjects"
	"gorm.io/gorm"
)

type bookRepository struct {
	db *gorm.DB
}

func NewBookRepository(db *gorm.DB) repositories.BookRepository {
	return &bookRepository{db: db}
}

func (r *bookRepository) FindAll(_ context.Context, params valueobjects.BookListParams) ([]entities.Book, int64, error) {
	var books []entities.Book
	var total int64

	sortableFields := map[string]string{
		"id":         "id",
		"title":      "title",
		"author":     "author",
		"created_at": "created_at",
		"updated_at": "updated_at",
	}

	if err := r.db.Model(&entities.Book{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	orderClause := fmt.Sprintf("%s %s", sortableFields[params.Sort], params.Order)
	if err := r.db.Order(orderClause).Offset(params.Offset()).Limit(params.PageSize).Find(&books).Error; err != nil {
		return nil, 0, err
	}

	return books, total, nil
}

func (r *bookRepository) FindByID(_ context.Context, id string) (*entities.Book, error) {
	var book entities.Book
	if err := r.db.Where("id = ?", id).First(&book).Error; err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewBookNotFound(id)
		}
		return nil, err
	}
	return &book, nil
}

func (r *bookRepository) Create(_ context.Context, book *entities.Book) error {
	return r.db.Create(book).Error
}

func (r *bookRepository) Update(_ context.Context, book *entities.Book) error {
	return r.db.Save(book).Error
}

func (r *bookRepository) Delete(_ context.Context, book *entities.Book) error {
	return r.db.Delete(book).Error
}
