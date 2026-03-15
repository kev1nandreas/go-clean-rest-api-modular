package migration

import (
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/entities"
	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&entities.Book{})
}
