package main

import (
	"github.com/silasenrique/pass/internal/api"
	"github.com/silasenrique/pass/internal/factory"
	"github.com/silasenrique/pass/internal/service"
)

func main() {
	validator, err := factory.NewValidatePasswordFactory()
	if err != nil {
		panic(err)
	}

	svc := service.NewValidationService(validator)

	api.NewAPI().LoadRotes(svc).Run()
}
