package factory_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/silasenrique/pass/internal/factory"
	"github.com/silasenrique/pass/internal/validators"
)

func TestFactory_NewValidatePasswordFactory(t *testing.T) {
	cases := []struct {
		name     string
		env      string
		wantErr  error
		wantType interface{}
	}{
		{name: "carregando o default", env: "", wantErr: nil, wantType: &validators.UnicodeValidate{}},
		{name: "unicode", env: "unicode", wantErr: nil, wantType: &validators.UnicodeValidate{}},
		{name: "regex", env: "regex", wantErr: nil, wantType: &validators.RegexValidate{}},
		{name: "validador ainda nao implementado", env: "custom", wantErr: factory.ErrValidatorNotImplemented},
		{name: "validador invalido", env: "xpto", wantErr: factory.ErrValidatorNotIncluded},
	}

	for _, tc := range cases {
		t.Run(tc.env, func(t *testing.T) {
			t.Setenv("PASSWORD_VALIDATOR_TYPE", tc.env)

			validator, err := factory.NewValidatePasswordFactory()

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Errorf("erro esperado [%s], erro retornado [%s]", tc.wantErr, err)
				}

				if validator != nil {
					t.Errorf("o validador foi instanciado mesmo esperando um erro")
				}

				return
			}

			if err != nil {
				t.Errorf("erro nao esperado retornado! erro [%s]", err)
			}

			if validator == nil {
				t.Error("o validador nao foi instanciado")
			}

			if reflect.TypeOf(validator) != reflect.TypeOf(tc.wantType) {
				t.Errorf("esperado tipo [%T], obtido [%T]", tc.wantType, validator)
			}
		})
	}

}
