package factory

import (
	"errors"
	"os"

	"github.com/silasenrique/pass/internal/validators"
)

func NewValidatePasswordFactory() (validators.PasswordValidator, error) {
	env := os.Getenv("PASSWORD_VALIDATOR_TYPE")
	if env == "" {
		env = "unicode"
	}

	switch env {
	case "unicode":
		return validators.NewUnicodeValidate(), nil
	case "regex":
		return validators.NewRegexValidate(), nil
	case "library":
		return nil, errors.New("validadr '" + env + "não implementado")
	default:
		return nil, errors.New("validadr '" + env + "' invalido")
	}
}
