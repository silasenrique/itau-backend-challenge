package main

import (
	"github.com/silasenrique/pass/internal/factory"
	"github.com/silasenrique/pass/internal/handlers"
	"github.com/silasenrique/pass/internal/service"
)

func main() {
	validator, err := factory.NewValidatePasswordFactory()
	if err != nil {
		panic(err)
	}

	svc := service.NewValidationService(validator)

	handlers.NewAPI().LoadRotes(svc).Run()
}
