package domain_test

import (
	"slices"
	"testing"

	"github.com/silasenrique/pass/internal/domain"
)

func TestRequirements_PassRequirements(t *testing.T) {
	cases := []struct {
		name       string
		req        domain.Requirements
		wantResult bool
		wantWarn   []string
	}{
		{
			name: "todos passam",
			req: domain.Requirements{
				Size: true, Special: true, Numbers: true,
				Space: false, Repeated: false, Lower: true, Upper: true},
			wantResult: true,
			wantWarn:   []string{},
		},
		{
			name: "sem maiusulas",
			req: domain.Requirements{
				Size: true, Special: true, Numbers: true,
				Space: false, Repeated: false, Lower: true, Upper: false},
			wantResult: false,
			wantWarn:   []string{domain.WarningPassUpperInput},
		},
		{
			name: "sem minusculas",
			req: domain.Requirements{
				Size: true, Special: true, Numbers: true,
				Space: false, Repeated: false, Lower: false, Upper: true},
			wantResult: false,
			wantWarn:   []string{domain.WarningPassLowerInput},
		},
		{
			name: "sem especiais",
			req: domain.Requirements{Size: true, Special: false,
				Numbers: true, Space: false, Repeated: false, Lower: true, Upper: true},
			wantResult: false,
			wantWarn:   []string{domain.WarningPassSpecialInput},
		},
		{
			name: "sem numeros",
			req: domain.Requirements{Size: true, Special: true,
				Numbers: false, Space: false, Repeated: false, Lower: true, Upper: true},
			wantResult: false,
			wantWarn:   []string{domain.WarningPassNumberInput},
		},
		{
			name: "com espaços",
			req: domain.Requirements{Size: true, Special: true,
				Numbers: true, Space: true, Repeated: false, Lower: true, Upper: true},
			wantResult: false,
			wantWarn:   []string{domain.WarningPassSpaceInput},
		},
		{
			name: "caracteres repetidos",
			req: domain.Requirements{Size: true, Special: true,
				Numbers: true, Space: false, Repeated: true, Lower: true, Upper: true},
			wantResult: false,
			wantWarn:   []string{domain.WarningPassRepeatRune},
		},
		{
			name: "sem tamanho esperado",
			req: domain.Requirements{Size: false, Special: true,
				Numbers: true, Space: false, Repeated: false, Lower: true, Upper: true},
			wantResult: false,
			wantWarn:   []string{domain.WarningPassLengthSize},
		},
		{
			name: "multiplos erros",
			req: domain.Requirements{Size: false, Special: false,
				Numbers: false, Space: true, Repeated: true, Lower: false, Upper: false},
			wantResult: false,
			wantWarn: []string{
				domain.WarningPassLengthSize,
				domain.WarningPassUpperInput,
				domain.WarningPassLowerInput,
				domain.WarningPassNumberInput,
				domain.WarningPassSpaceInput,
				domain.WarningPassSpecialInput,
				domain.WarningPassRepeatRune,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.req.PassRequirements()
			if result.Result != tc.wantResult {
				t.Errorf("resultado nao esperado! recebido %v, esperado %v", result.Result, tc.wantResult)
			}

			if len(result.Warning) != len(tc.wantWarn) {
				t.Errorf("quantidade de warnings nao esperado! recebido %v, esperado %v", len(result.Warning), len(tc.wantWarn))
			}

			for _, warning := range tc.wantWarn {
				if !slices.Contains(result.Warning, warning) {
					t.Errorf("warning esperado nao foi retornado; esperado: %s", warning)
				}
			}

			for _, warning := range result.Warning {
				if !slices.Contains(tc.wantWarn, warning) {
					t.Errorf("warning %s nao era esperado", warning)
				}
			}
		})
	}
}
