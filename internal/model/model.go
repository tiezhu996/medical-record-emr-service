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
		return fmt.Errorf("name is empty")
	}
	if p.Age < 0 || p.Age > 150 {
		return fmt.Errorf("age out of range")
	}
	return nil
}
