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
		if err != nil && (errors.Is(err, model.ErrMissingName) || errors.Is(err, model.ErrInvalidAge)) {
			invalid++
		}
	}
	return invalid
}
