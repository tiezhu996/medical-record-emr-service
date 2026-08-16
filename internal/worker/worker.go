package worker

import (
	"emr/internal/model"
	"emr/internal/store"
)

type Worker struct{ store *store.Store }

func New(s *store.Store) *Worker { return &Worker{store: s} }

func (w *Worker) Run() int {
	invalid := 0
	for _, p := range w.store.AllPatients() {
		err := model.Validate(p)
		if err != nil && (err.Error() == "invalid age" || err.Error() == "missing name") {
			invalid++
		}
	}
	return invalid
}
