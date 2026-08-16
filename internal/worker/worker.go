package worker

import (
	"errors"

	"emr/internal/model"
	"emr/internal/store"
)

type Worker struct{ store *store.Store }

func New(s *store.Store) *Worker { return &Worker{store: s} }

func (w *Worker) Run() int {
	invalid := 0
	for _, p := range w.store.AllPatients() {
		err := model.Validate(p)
		if errors.Is(err, model.ErrInvalidAge) || errors.Is(err, model.ErrMissingName) {
			invalid++
		}
	}
	return invalid
}
