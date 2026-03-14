package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/entities"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/repositories"
	"github.com/kev1nandreas/go-rest-api-template/shared/cache"
)

type Service interface {
	FindBooks(ctx context.Context, offset, limit int) ([]entities.Book, int64, error)
	FindBook(ctx context.Context, id string) (*entities.Book, error)
	CreateBook(ctx context.Context, input entities.CreateBookRequest) (*entities.Book, error)
	UpdateBook(ctx context.Context, id string, input entities.UpdateBookRequest) (*entities.Book, error)
	DeleteBook(ctx context.Context, id string) error
}

type bookService struct {
	repo  repositories.BookRepository
	cache cache.Cache
}

func New(repo repositories.BookRepository, cacheClient cache.Cache) Service {
	return &bookService{repo: repo, cache: cacheClient}
}

func (s *bookService) FindBooks(ctx context.Context, offset, limit int) ([]entities.Book, int64, error) {
	cacheKey := fmt.Sprintf("books:%d:%d", offset, limit)
	if cached, err := s.cache.Get(ctx, cacheKey).Result(); err == nil {
		var books []entities.Book
		if err := json.Unmarshal([]byte(cached), &books); err == nil {
			return books, int64(len(books)), nil
		}
	}

	books, total, err := s.repo.FindAll(ctx, offset, limit)
	if err != nil {
		return nil, 0, err
	}

	if payload, err := json.Marshal(books); err == nil {
		_ = s.cache.Set(ctx, cacheKey, payload, 0).Err()
	}

	return books, total, nil
}

func (s *bookService) FindBook(ctx context.Context, id string) (*entities.Book, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *bookService) CreateBook(ctx context.Context, input entities.CreateBookRequest) (*entities.Book, error) {
	book := &entities.Book{Title: input.Title, Author: input.Author}
	if err := s.repo.Create(ctx, book); err != nil {
		return nil, err
	}
	_ = s.invalidateListCache(ctx)
	return book, nil
}

func (s *bookService) UpdateBook(ctx context.Context, id string, input entities.UpdateBookRequest) (*entities.Book, error) {
	book, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, book, input); err != nil {
		return nil, err
	}

	_ = s.invalidateListCache(ctx)
	return book, nil
}

func (s *bookService) DeleteBook(ctx context.Context, id string) error {
	book, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, book); err != nil {
		return err
	}

	return s.invalidateListCache(ctx)
}

func (s *bookService) invalidateListCache(ctx context.Context) error {
	keys, err := s.cache.Keys(ctx, "books:*").Result()
	if err != nil || len(keys) == 0 {
		return nil
	}
	return s.cache.Del(ctx, keys...).Err()
}
