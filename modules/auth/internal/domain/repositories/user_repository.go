package repositories

import (
	"context"

	"github.com/kev1nandreas/go-rest-api-template/modules/auth/internal/domain/entities"
)

type UserRepository interface {
	FindByUsername(ctx context.Context, username string) (*entities.User, error)
	Create(ctx context.Context, user *entities.User) error
}
