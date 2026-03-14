package booksystem

import (
	"fmt"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/gin-gonic/gin"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/app/services"
	bookentities "github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/entities"
	bookpostgres "github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/infrastructures/postgres"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/presentation/controllers"
	bookroutes "github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/presentation/routes"
	"github.com/kev1nandreas/go-rest-api-template/shared/cache"
	"gorm.io/gorm"
)

type Module struct {
	controller *controllers.Controller
}

func New(db *gorm.DB, cacheClient cache.Cache) *Module {
	repo := bookpostgres.NewBookRepository(db)
	service := services.New(repo, cacheClient)
	ctrl := controllers.New(service)

	return &Module{controller: ctrl}
}

func (m *Module) Register(rg *gin.RouterGroup) {
	bookroutes.Register(rg, m.controller)
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&bookentities.Book{})
}

func SeedRandomBooks(db *gorm.DB, count int) error {
	for i := 0; i < count; i++ {
		if err := db.Create(&bookentities.Book{Title: gofakeit.BookTitle(), Author: gofakeit.Name()}).Error; err != nil {
			return fmt.Errorf("seed book %d: %w", i, err)
		}
	}

	return nil
}
