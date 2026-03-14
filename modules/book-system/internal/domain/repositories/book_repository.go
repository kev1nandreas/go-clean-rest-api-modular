package repositories

import (
	"context"

	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/entities"
)

type BookRepository interface {
	FindAll(ctx context.Context, offset, limit int) ([]entities.Book, int64, error)
	FindByID(ctx context.Context, id string) (*entities.Book, error)
	Create(ctx context.Context, book *entities.Book) error
	Update(ctx context.Context, book *entities.Book, input entities.UpdateBookRequest) error
	Delete(ctx context.Context, book *entities.Book) error
}
