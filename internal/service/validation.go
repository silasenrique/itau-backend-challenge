package service

import (
	"github.com/silasenrique/pass/internal/validators"
)

type ValidationService struct {
	validator validators.PasswordValidator
}

func NewValidationService(validator validators.PasswordValidator) *ValidationService {
	return &ValidationService{validator}
}

func (v *ValidationService) Validate(password string) *validators.ValidateResult {
	return v.validator.Validate(password)
}
