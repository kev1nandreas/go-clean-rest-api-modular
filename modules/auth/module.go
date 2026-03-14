package auth

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/kev1nandreas/go-rest-api-template/modules/auth/internal/app/security"
	"github.com/kev1nandreas/go-rest-api-template/modules/auth/internal/app/services"
	authentities "github.com/kev1nandreas/go-rest-api-template/modules/auth/internal/domain/entities"
	authpostgres "github.com/kev1nandreas/go-rest-api-template/modules/auth/internal/infrastructures/postgres"
	"github.com/kev1nandreas/go-rest-api-template/modules/auth/internal/presentation/controllers"
	authroutes "github.com/kev1nandreas/go-rest-api-template/modules/auth/internal/presentation/routes"
	"gorm.io/gorm"
)

type Module struct {
	controller *controllers.Controller
}

func New(db *gorm.DB) *Module {
	repo := authpostgres.NewUserRepository(db)
	service := services.New(repo)
	ctrl := controllers.New(service)

	return &Module{controller: ctrl}
}

func (m *Module) Register(rg *gin.RouterGroup) {
	authroutes.Register(rg, m.controller)
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&authentities.User{})
}

func SeedDefaultUser(db *gorm.DB, username, password string) error {
	hashed, err := security.HashPassword(password)
	if err != nil {
		return err
	}

	err = db.Create(&authentities.User{Username: username, Password: hashed}).Error
	if err != nil && errors.Is(err, gorm.ErrDuplicatedKey) {
		return nil
	}

	return err
}
