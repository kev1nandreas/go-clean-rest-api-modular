package services

import (
	"context"

	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/app/commands"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/app/listeners"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/app/queries"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/entities"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/valueobjects"
)

type Service interface {
	FindBooks(ctx context.Context, params valueobjects.BookListParams) ([]entities.Book, int64, error)
	FindBook(ctx context.Context, id string) (*entities.Book, error)
	CreateBook(ctx context.Context, input entities.CreateBookRequest, source string) (*entities.Book, error)
	UpdateBook(ctx context.Context, id string, input entities.UpdateBookRequest, source string) (*entities.Book, error)
	DeleteBook(ctx context.Context, id string, source string) error
}

type Dependencies struct {
	ListBooks  *queries.ListBooksHandler
	FindBook   *queries.FindBookHandler
	CreateBook *commands.CreateBookHandler
	UpdateBook *commands.UpdateBookHandler
	DeleteBook *commands.DeleteBookHandler
	Dispatcher *listeners.Dispatcher
}

type bookService struct {
	listBooks  *queries.ListBooksHandler
	findBook   *queries.FindBookHandler
	createBook *commands.CreateBookHandler
	updateBook *commands.UpdateBookHandler
	deleteBook *commands.DeleteBookHandler
	dispatcher *listeners.Dispatcher
}

func New(deps Dependencies) Service {
	return &bookService{
		listBooks:  deps.ListBooks,
		findBook:   deps.FindBook,
		createBook: deps.CreateBook,
		updateBook: deps.UpdateBook,
		deleteBook: deps.DeleteBook,
		dispatcher: deps.Dispatcher,
	}
}

func (s *bookService) FindBooks(ctx context.Context, params valueobjects.BookListParams) ([]entities.Book, int64, error) {
	return s.listBooks.Handle(ctx, params)
}

func (s *bookService) FindBook(ctx context.Context, id string) (*entities.Book, error) {
	return s.findBook.Handle(ctx, id)
}

func (s *bookService) CreateBook(ctx context.Context, input entities.CreateBookRequest, source string) (*entities.Book, error) {
	book, event, err := s.createBook.Handle(ctx, input, source)
	if err != nil {
		return nil, err
	}
	_ = s.dispatcher.Dispatch(ctx, event)
	return book, nil
}

func (s *bookService) UpdateBook(ctx context.Context, id string, input entities.UpdateBookRequest, source string) (*entities.Book, error) {
	book, event, err := s.updateBook.Handle(ctx, id, input, source)
	if err != nil {
		return nil, err
	}

	_ = s.dispatcher.Dispatch(ctx, event)
	return book, nil
}

func (s *bookService) DeleteBook(ctx context.Context, id string, source string) error {
	event, err := s.deleteBook.Handle(ctx, id, source)
	if err != nil {
		return err
	}

	_ = s.dispatcher.Dispatch(ctx, event)
	return nil
}
