package service

import (
	"github.com/silasenrique/pass/internal/factory"
	"github.com/silasenrique/pass/internal/validators"
)

type ValidationService struct {
	validator validators.PasswordValidator
}

func NewValidationService() (*ValidationService, error) {
	svc, err := factory.NewValidatePasswordFactory()
	if err != nil {
		return nil, err
	}

	return &ValidationService{svc}, nil
}

func (v *ValidationService) Validate(password string) *validators.ValidateResult {
	return v.validator.Validate(password)
}
