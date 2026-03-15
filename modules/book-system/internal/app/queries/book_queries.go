package queries

import (
	"context"
	"strings"

	apperrors "github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/app/errors"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/entities"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/repositories"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/valueobjects"
)

type BookListCache interface {
	GetList(ctx context.Context, params valueobjects.BookListParams) ([]entities.Book, int64, bool, error)
	StoreList(ctx context.Context, params valueobjects.BookListParams, books []entities.Book, total int64) error
}

type ListBooksHandler struct {
	repo  repositories.BookRepository
	cache BookListCache
}

func NewListBooksHandler(repo repositories.BookRepository, cache BookListCache) *ListBooksHandler {
	return &ListBooksHandler{repo: repo, cache: cache}
}

func (h *ListBooksHandler) Handle(ctx context.Context, params valueobjects.BookListParams) ([]entities.Book, int64, error) {
	if h.cache != nil {
		books, total, found, err := h.cache.GetList(ctx, params)
		if err == nil && found {
			return books, total, nil
		}
	}

	books, total, err := h.repo.FindAll(ctx, params)
	if err != nil {
		return nil, 0, err
	}

	if h.cache != nil {
		_ = h.cache.StoreList(ctx, params, books, total)
	}

	return books, total, nil
}

type FindBookHandler struct {
	repo repositories.BookRepository
}

func NewFindBookHandler(repo repositories.BookRepository) *FindBookHandler {
	return &FindBookHandler{repo: repo}
}

func (h *FindBookHandler) Handle(ctx context.Context, id string) (*entities.Book, error) {
	if strings.TrimSpace(id) == "" {
		return nil, apperrors.NewBookNotFound(id)
	}

	return h.repo.FindByID(ctx, id)
}
