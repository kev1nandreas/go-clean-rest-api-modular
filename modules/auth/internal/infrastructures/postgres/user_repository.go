package postgres

import (
	"context"

	"github.com/kev1nandreas/go-rest-api-template/modules/auth/internal/domain/entities"
	"github.com/kev1nandreas/go-rest-api-template/modules/auth/internal/domain/repositories"
	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) repositories.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) FindByUsername(_ context.Context, username string) (*entities.User, error) {
	var user entities.User
	if err := r.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Create(_ context.Context, user *entities.User) error {
	return r.db.Create(user).Error
}
