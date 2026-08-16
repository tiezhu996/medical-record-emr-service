package store

import (
	"errors"
	"testing"

	"emr/internal/model"
)

func TestGetNotFound(t *testing.T) {
	s := New()
	if _, err := s.Get("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	_ = s.Save(model.Patient{ID: "p1", Name: "x", Age: 1})
	if _, err := s.Get("p1"); err != nil {
		t.Fatalf("found patient should not error: %v", err)
	}
}
