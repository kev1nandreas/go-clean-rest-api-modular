package commands

import (
	"context"

	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/entities"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/events"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/repositories"
)

type CreateBookHandler struct {
	repo repositories.BookRepository
}

func NewCreateBookHandler(repo repositories.BookRepository) *CreateBookHandler {
	return &CreateBookHandler{repo: repo}
}

func (h *CreateBookHandler) Handle(ctx context.Context, input entities.CreateBookRequest, source string) (*entities.Book, *events.BookEvent, error) {
	book := entities.NewBook(input)
	if err := h.repo.Create(ctx, book); err != nil {
		return nil, nil, err
	}

	return book, events.NewBookEvent(events.BookCreatedEvent, book, source), nil
}

type UpdateBookHandler struct {
	repo repositories.BookRepository
}

func NewUpdateBookHandler(repo repositories.BookRepository) *UpdateBookHandler {
	return &UpdateBookHandler{repo: repo}
}

func (h *UpdateBookHandler) Handle(ctx context.Context, id string, input entities.UpdateBookRequest, source string) (*entities.Book, *events.BookEvent, error) {
	book, err := h.repo.FindByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	book.ApplyUpdate(input)
	if err := h.repo.Update(ctx, book); err != nil {
		return nil, nil, err
	}

	return book, events.NewBookEvent(events.BookUpdatedEvent, book, source), nil
}

type DeleteBookHandler struct {
	repo repositories.BookRepository
}

func NewDeleteBookHandler(repo repositories.BookRepository) *DeleteBookHandler {
	return &DeleteBookHandler{repo: repo}
}

func (h *DeleteBookHandler) Handle(ctx context.Context, id string, source string) (*events.BookEvent, error) {
	book, err := h.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	event := events.NewBookEvent(events.BookDeletedEvent, book, source)
	if err := h.repo.Delete(ctx, book); err != nil {
		return nil, err
	}

	return event, nil
}
