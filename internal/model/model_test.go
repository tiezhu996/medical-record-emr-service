package model

import (
	"errors"
	"testing"
)

func TestValidateSentinels(t *testing.T) {
	if !errors.Is(Validate(Patient{ID: "a", Name: "", Age: 10}), ErrMissingName) {
		t.Fatal("expected ErrMissingName")
	}
	if !errors.Is(Validate(Patient{ID: "a", Name: "x", Age: 200}), ErrInvalidAge) {
		t.Fatal("expected ErrInvalidAge")
	}
	if err := Validate(Patient{ID: "a", Name: "x", Age: 30}); err != nil {
		t.Fatalf("valid patient should pass, got %v", err)
	}
}
