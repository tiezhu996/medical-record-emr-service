package main

import (
	"fmt"

	"emr/internal/model"
	"emr/internal/service"
	"emr/internal/store"
	"emr/internal/worker"
)

func main() {
	st := store.New()
	svc := service.New(st)
	_ = svc.Admit(model.Patient{ID: "p1", Name: "张三", Age: 30})
	fmt.Println("invalid=", worker.New(st).Run())
}
