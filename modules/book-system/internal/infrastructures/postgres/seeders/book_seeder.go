package seeders

import (
	"fmt"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/entities"
	"gorm.io/gorm"
)

func SeedRandomBooks(db *gorm.DB, count int) error {
	for i := 0; i < count; i++ {
		book := entities.NewBook(entities.CreateBookRequest{
			Title:  gofakeit.BookTitle(),
			Author: gofakeit.Name(),
		})

		if err := db.Create(book).Error; err != nil {
			return fmt.Errorf("seed book %d: %w", i, err)
		}
	}

	return nil
}
