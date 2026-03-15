package mongo

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/events"
)

type ActivityDocument struct {
	Collection string    `json:"collection"`
	EventType  string    `json:"event_type"`
	BookID     string    `json:"book_id"`
	Title      string    `json:"title"`
	Author     string    `json:"author"`
	Source     string    `json:"source"`
	LoggedAt   time.Time `json:"logged_at"`
}

type BookActivityLogRepository struct{}

func NewBookActivityLogRepository() *BookActivityLogRepository {
	return &BookActivityLogRepository{}
}

func (r *BookActivityLogRepository) Record(_ context.Context, event events.BookEvent) error {
	doc := ActivityDocument{
		Collection: "book_activity_logs",
		EventType:  string(event.Type),
		BookID:     event.BookID,
		Title:      event.Title,
		Author:     event.Author,
		Source:     event.Source,
		LoggedAt:   time.Now().UTC(),
	}

	payload, err := json.Marshal(doc)
	if err != nil {
		return err
	}

	log.Printf("book-system mongo audit example: %s", payload)
	return nil
}
