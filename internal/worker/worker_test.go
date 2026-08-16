package worker

import (
	"testing"

	"emr/internal/model"
	"emr/internal/store"
)

func TestRunCountsInvalid(t *testing.T) {
	s := store.New()
	_ = s.Save(model.Patient{ID: "ok", Name: "x", Age: 30})
	_ = s.Save(model.Patient{ID: "bad", Name: "", Age: 30})
	if got := New(s).Run(); got != 1 {
		t.Fatalf("invalid=%d want 1", got)
	}
}
