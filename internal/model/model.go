package model

import "fmt"

var (
	ErrMissingName = fmt.Errorf("missing name")
	ErrInvalidAge  = fmt.Errorf("invalid age")
)

type Patient struct {
	ID   string
	Name string
	Age  int
}

func Validate(p Patient) error {
	if p.Name == "" {
		return ErrMissingName
	}
	if p.Age < 0 || p.Age > 150 {
		return ErrInvalidAge
	}
	return nil
}
