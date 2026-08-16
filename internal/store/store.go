package store

import (
	"errors"
	"fmt"
	"sync"

	"emr/internal/model"
)

var ErrNotFound = errors.New("not found")

type Store struct {
	mu       sync.Mutex
	patients map[string]model.Patient
}

func New() *Store { return &Store{patients: map[string]model.Patient{}} }

func (s *Store) Save(p model.Patient) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p.ID == "" {
		return fmt.Errorf("save: %w", fmt.Errorf("patient id required"))
	}
	s.patients[p.ID] = p
	return nil
}

func (s *Store) Get(id string) (model.Patient, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.patients[id]
	if !ok {
		return model.Patient{}, fmt.Errorf("no such patient %s: %w", id, ErrNotFound)
	}
	return p, nil
}

func (s *Store) AllPatients() []model.Patient {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]model.Patient, 0, len(s.patients))
	for _, p := range s.patients {
		out = append(out, p)
	}
	return out
}
