package events

import (
	"time"

	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/entities"
)

type BookEventType string

const (
	BookCreatedEvent BookEventType = "book.created"
	BookUpdatedEvent BookEventType = "book.updated"
	BookDeletedEvent BookEventType = "book.deleted"
)

type BookEvent struct {
	Type       BookEventType `json:"type"`
	BookID     string        `json:"book_id"`
	Title      string        `json:"title"`
	Author     string        `json:"author"`
	Source     string        `json:"source"`
	OccurredAt time.Time     `json:"occurred_at"`
}

func NewBookEvent(eventType BookEventType, book *entities.Book, source string) *BookEvent {
	if book == nil {
		return nil
	}

	if source == "" {
		source = "book-system"
	}

	return &BookEvent{
		Type:       eventType,
		BookID:     book.ID,
		Title:      book.Title,
		Author:     book.Author,
		Source:     source,
		OccurredAt: time.Now().UTC(),
	}
}
