package service

import (
	"errors"
	"testing"

	"emr/internal/model"
	"emr/internal/store"
)

func TestAdmitWrapsValidation(t *testing.T) {
	s := New(store.New())
	if err := s.Admit(model.Patient{ID: "p1", Name: "", Age: 10}); !errors.Is(err, model.ErrMissingName) {
		t.Fatalf("expected ErrMissingName, got %v", err)
	}
	if err := s.Admit(model.Patient{ID: "p1", Name: "x", Age: 200}); !errors.Is(err, model.ErrInvalidAge) {
		t.Fatalf("expected ErrInvalidAge, got %v", err)
	}
}

func TestGetWrapsNotFound(t *testing.T) {
	s := New(store.New())
	if _, err := s.Get("missing"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
