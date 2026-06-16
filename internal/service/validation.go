package service

import (
	"github.com/silasenrique/pass/internal/domain"
)

type ValidationService struct {
	validator domain.PasswordValidator
}

func NewValidationService(validator domain.PasswordValidator) *ValidationService {
	return &ValidationService{validator}
}

func (v *ValidationService) Validate(password *domain.Password) *domain.ValidateResult {
	return v.validator.Validate(password)
}
