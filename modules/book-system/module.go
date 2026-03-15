package booksystem

import (
	"github.com/gin-gonic/gin"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/app/providers"
	bookmigration "github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/infrastructures/postgres/migration"
	bookseeders "github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/infrastructures/postgres/seeders"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/presentation/controllers"
	bookroutes "github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/presentation/routes"
	"github.com/kev1nandreas/go-rest-api-template/shared/cache"
	"gorm.io/gorm"
)

type Module struct {
	controller *controllers.Controller
}

func New(db *gorm.DB, cacheClient cache.Cache) *Module {
	deps := providers.NewModuleDependencies(db, cacheClient)
	ctrl := deps.Controller

	return &Module{controller: ctrl}
}

func (m *Module) Register(rg *gin.RouterGroup) {
	bookroutes.Register(rg, m.controller)
}

func AutoMigrate(db *gorm.DB) error {
	return bookmigration.AutoMigrate(db)
}

func SeedRandomBooks(db *gorm.DB, count int) error {
	return bookseeders.SeedRandomBooks(db, count)
}
