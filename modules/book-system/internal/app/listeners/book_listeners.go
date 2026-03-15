package listeners

import (
	"context"
	"fmt"
	"strings"

	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/events"
)

type BookEventListener interface {
	HandleBookEvent(ctx context.Context, event events.BookEvent) error
}

type CacheInvalidator interface {
	InvalidateList(ctx context.Context) error
}

type ActivityLogger interface {
	Record(ctx context.Context, event events.BookEvent) error
}

type Dispatcher struct {
	listeners []BookEventListener
}

func NewDispatcher(listeners ...BookEventListener) *Dispatcher {
	return &Dispatcher{listeners: listeners}
}

func (d *Dispatcher) Dispatch(ctx context.Context, event *events.BookEvent) error {
	if d == nil || event == nil {
		return nil
	}

	var failures []string
	for _, listener := range d.listeners {
		if listener == nil {
			continue
		}

		if err := listener.HandleBookEvent(ctx, *event); err != nil {
			failures = append(failures, err.Error())
		}
	}

	if len(failures) == 0 {
		return nil
	}

	return fmt.Errorf("book event dispatch failed: %s", strings.Join(failures, "; "))
}

type CacheInvalidationListener struct {
	cache CacheInvalidator
}

func NewCacheInvalidationListener(cache CacheInvalidator) *CacheInvalidationListener {
	return &CacheInvalidationListener{cache: cache}
}

func (l *CacheInvalidationListener) HandleBookEvent(ctx context.Context, _ events.BookEvent) error {
	if l == nil || l.cache == nil {
		return nil
	}

	return l.cache.InvalidateList(ctx)
}

type ActivityLogListener struct {
	logger ActivityLogger
}

func NewActivityLogListener(logger ActivityLogger) *ActivityLogListener {
	return &ActivityLogListener{logger: logger}
}

func (l *ActivityLogListener) HandleBookEvent(ctx context.Context, event events.BookEvent) error {
	if l == nil || l.logger == nil {
		return nil
	}

	return l.logger.Record(ctx, event)
}
