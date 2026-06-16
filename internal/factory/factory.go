package factory

import (
	"errors"
	"os"

	"github.com/silasenrique/pass/internal/domain"
	"github.com/silasenrique/pass/internal/validators"
)

var (
	ErrValidatorNotImplemented = errors.New("validador não implementado")
	ErrValidatorNotIncluded    = errors.New("validador não contemplado. validadores esperados: unicode, regex")
)

func NewValidatePasswordFactory() (domain.PasswordValidator, error) {
	env := os.Getenv("PASSWORD_VALIDATOR_TYPE")
	if env == "" {
		env = "unicode"
	}

	switch env {
	case "unicode":
		return validators.NewUnicodeValidate(), nil
	case "regex":
		return validators.NewRegexValidate(), nil
	case "custom":
		return nil, ErrValidatorNotImplemented
	default:
		return nil, ErrValidatorNotIncluded
	}
}
