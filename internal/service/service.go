package service

import (
	"fmt"

	"emr/internal/model"
	"emr/internal/store"
)

type Service struct{ store *store.Store }

func New(s *store.Store) *Service { return &Service{store: s} }

func (s *Service) Admit(p model.Patient) error {
	if err := model.Validate(p); err != nil {
		return fmt.Errorf("admit %s: %w", p.ID, err)
	}
	if err := s.store.Save(p); err != nil {
		return fmt.Errorf("admit %s: %w", p.ID, err)
	}
	return nil
}

func (s *Service) Get(id string) (model.Patient, error) {
	p, err := s.store.Get(id)
	if err != nil {
		return model.Patient{}, fmt.Errorf("get %s: %w", id, err)
	}
	return p, nil
}
