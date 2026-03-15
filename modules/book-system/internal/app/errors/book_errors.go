package apperrors

import (
	stderrors "errors"
	"fmt"
)

var ErrBookNotFound = stderrors.New("book not found")

func NewBookNotFound(id string) error {
	if id == "" {
		return ErrBookNotFound
	}

	return fmt.Errorf("%w: %s", ErrBookNotFound, id)
}

func IsBookNotFound(err error) bool {
	return stderrors.Is(err, ErrBookNotFound)
}
