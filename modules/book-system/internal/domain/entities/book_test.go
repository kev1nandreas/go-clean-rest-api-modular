package entities

import "testing"

func TestBookStructExists(t *testing.T) {
	b := Book{Title: "T", Author: "A"}
	if b.Title == "" || b.Author == "" {
		t.Fatal("invalid book")
	}
}
