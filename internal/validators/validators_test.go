package validators_test

import (
	"slices"
	"testing"

	"github.com/silasenrique/pass/internal/domain"
	"github.com/silasenrique/pass/internal/validators"
)

type validatePasswordTestTable struct {
	name     string
	password domain.Password
	req      domain.ValidateResult
}

func validatePasswordTestTableData() []validatePasswordTestTable {
	return []validatePasswordTestTable{
		{
			name:     "sucesso 1",
			password: domain.Password{Value: "AbTp9!fok"},
			req: domain.ValidateResult{
				Result:  true,
				Warning: []string{},
			},
		},
		{
			name:     "sucesso 2",
			password: domain.Password{Value: "AbTp9!fokc#lL"},
			req: domain.ValidateResult{
				Result:  true,
				Warning: []string{},
			},
		},
		{
			name:     "informando caracteres nao ascii",
			password: domain.Password{Value: "ÁbTp9!fók"},
			req: domain.ValidateResult{
				Result:  false,
				Warning: []string{domain.WarningNoASCIIChar},
			},
		},
		{
			name:     "sem caracter maiusculo",
			password: domain.Password{Value: "abtp9!fok"},
			req: domain.ValidateResult{
				Result:  false,
				Warning: []string{domain.WarningPassUpperInput},
			},
		},
		{
			name:     "sem caracter minusculo",
			password: domain.Password{Value: "ABTP9!FOK"},
			req: domain.ValidateResult{
				Result:  false,
				Warning: []string{domain.WarningPassLowerInput},
			},
		},
		{
			name:     "sem caracter especial",
			password: domain.Password{Value: "abtp9Lfok"},
			req: domain.ValidateResult{
				Result:  false,
				Warning: []string{domain.WarningPassSpecialInput},
			},
		},
		{
			name:     "sem numeros",
			password: domain.Password{Value: "AbTp@!fok"},
			req: domain.ValidateResult{
				Result:  false,
				Warning: []string{domain.WarningPassNumberInput},
			},
		},
		{
			name:     "com espaços",
			password: domain.Password{Value: "AbTp1!f k"},
			req: domain.ValidateResult{
				Result:  false,
				Warning: []string{domain.WarningPassSpaceInput},
			},
		},
		{
			name:     "caracteres repetidos",
			password: domain.Password{Value: "AbTp1!ffk"},
			req: domain.ValidateResult{
				Result:  false,
				Warning: []string{domain.WarningPassRepeatRune},
			},
		},
		{
			name:     "fora do tamanho esperado",
			password: domain.Password{Value: "Ab!2"},
			req: domain.ValidateResult{
				Result:  false,
				Warning: []string{domain.WarningPassLengthSize},
			},
		},
		{
			name:     "multiplos erros - com espaco",
			password: domain.Password{Value: "  "},
			req: domain.ValidateResult{
				Result: false,
				Warning: []string{
					domain.WarningPassLengthSize,
					domain.WarningPassUpperInput,
					domain.WarningPassLowerInput,
					domain.WarningPassNumberInput,
					domain.WarningPassSpaceInput,
					domain.WarningPassSpecialInput,
					domain.WarningPassRepeatRune,
				},
			},
		},
		{
			name:     "multiplos erros - sem espaco",
			password: domain.Password{Value: ""},
			req: domain.ValidateResult{
				Result: false,
				Warning: []string{
					domain.WarningPassLengthSize,
					domain.WarningPassUpperInput,
					domain.WarningPassLowerInput,
					domain.WarningPassNumberInput,
					domain.WarningPassSpecialInput,
				},
			},
		},
		{
			name:     "case 1",
			password: domain.Password{Value: "aa"},
			req: domain.ValidateResult{
				Result: false,
				Warning: []string{
					domain.WarningPassUpperInput,
					domain.WarningPassSpecialInput,
					domain.WarningPassNumberInput,
					domain.WarningPassRepeatRune,
					domain.WarningPassLengthSize,
				},
			},
		},
		{
			name:     "case 2",
			password: domain.Password{Value: "AAAbbbCc"},
			req: domain.ValidateResult{
				Result: false,
				Warning: []string{
					domain.WarningPassSpecialInput,
					domain.WarningPassNumberInput,
					domain.WarningPassRepeatRune,
					domain.WarningPassLengthSize,
				},
			},
		},
		{
			name:     "case 3",
			password: domain.Password{Value: "AbTp9!foo"},
			req: domain.ValidateResult{
				Result: false,
				Warning: []string{
					domain.WarningPassRepeatRune,
				},
			},
		},
		{
			name:     "case 4",
			password: domain.Password{Value: "AbTp9!foA"},
			req: domain.ValidateResult{
				Result: false,
				Warning: []string{
					domain.WarningPassRepeatRune,
				},
			},
		},
		{
			name:     "case 5",
			password: domain.Password{Value: "AbTp9 fok"},
			req: domain.ValidateResult{
				Result: false,
				Warning: []string{
					domain.WarningPassSpecialInput,
					domain.WarningPassSpaceInput,
				},
			},
		},
		{
			name:     "case 6",
			password: domain.Password{Value: "AbTp9!fok"},
			req: domain.ValidateResult{
				Result:  true,
				Warning: []string{},
			},
		},
		{
			name:     "case 7",
			password: domain.Password{Value: "ÁbTp9!fók"},
			req: domain.ValidateResult{
				Result: false,
				Warning: []string{
					domain.WarningNoASCIIChar,
				},
			},
		},
		{
			name:     "com tab",
			password: domain.Password{Value: "Ab!p9\tfok"},
			req: domain.ValidateResult{
				Result: false,
				Warning: []string{
					domain.WarningPassSpaceInput,
				},
			},
		},
	}
}

func TestUnicodeValidate_Validate(t *testing.T) {
	cases := validatePasswordTestTableData()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := validators.NewUnicodeValidate().Validate(&tc.password)

			if result.Result != tc.req.Result {
				t.Errorf("resultado nao esperado! esperado: %t, retornado %t", tc.req.Result, result.Result)
			}

			for _, warning := range tc.req.Warning {
				if !slices.Contains(result.Warning, warning) {
					t.Errorf("warning [%s] nao foi retornando", warning)
				}
			}

			for _, warning := range result.Warning {
				if !slices.Contains(tc.req.Warning, warning) {
					t.Errorf("nao era esperado o retorno do warning [%s]", warning)
				}
			}
		})
	}
}

func TestRegexValidate_Validate(t *testing.T) {
	cases := validatePasswordTestTableData()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := validators.NewRegexValidate().Validate(&tc.password)

			if result.Result != tc.req.Result {
				t.Errorf("resultado nao esperado! esperado: %t, retornado %t", tc.req.Result, result.Result)
			}

			for _, warning := range tc.req.Warning {
				if !slices.Contains(result.Warning, warning) {
					t.Errorf("warning [%s] nao foi retornando", warning)
				}
			}

			for _, warning := range result.Warning {
				if !slices.Contains(tc.req.Warning, warning) {
					t.Errorf("nao era esperado o retorno do warning [%s]", warning)
				}
			}
		})
	}
}
