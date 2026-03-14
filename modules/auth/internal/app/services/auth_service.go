package services

import (
	"context"
	"errors"

	"github.com/kev1nandreas/go-rest-api-template/modules/auth/internal/app/security"
	"github.com/kev1nandreas/go-rest-api-template/modules/auth/internal/domain/entities"
	"github.com/kev1nandreas/go-rest-api-template/modules/auth/internal/domain/repositories"
	"gorm.io/gorm"
)

type Service interface {
	Register(ctx context.Context, input entities.RegisterRequest) error
	Login(ctx context.Context, input entities.LoginRequest) (string, error)
}

type authService struct {
	userRepo repositories.UserRepository
}

func New(userRepo repositories.UserRepository) Service {
	return &authService{userRepo: userRepo}
}

func (s *authService) Register(ctx context.Context, input entities.RegisterRequest) error {
	_, err := s.userRepo.FindByUsername(ctx, input.Username)
	if err == nil {
		return errors.New("username already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	hashed, err := security.HashPassword(input.Password)
	if err != nil {
		return err
	}

	user := &entities.User{Username: input.Username, Password: hashed}
	return s.userRepo.Create(ctx, user)
}

func (s *authService) Login(ctx context.Context, input entities.LoginRequest) (string, error) {
	user, err := s.userRepo.FindByUsername(ctx, input.Username)
	if err != nil {
		return "", err
	}

	if err := security.ComparePassword(user.Password, input.Password); err != nil {
		return "", errors.New("invalid credentials")
	}

	return security.GenerateToken(user.Username)
}
