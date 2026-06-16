package domain_test

import (
	"testing"

	"github.com/silasenrique/pass/internal/domain"
)

func TestPassword_ContainRepeatedRune(t *testing.T) {
	cases := []struct {
		name     string
		password string
		result   bool
	}{
		{"case 1", "aa", true},
		{"case 2", "abcde", false},
		{"case 3", "11", true},
		{"case 4", "@@", true},
		{"case 5", "@aa", true},
		{"case 6", "1@#cfe", false},
		{"case 7", "1@#cfeEE", true},
		{"case 8", "1@#cfeE", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := domain.NewPassword(tc.password).ContainRepeatedRune()
			if result != tc.result {
				t.Errorf("esperado %t, retorntado %t", tc.result, result)
			}
		})
	}
}

func TestPassword_IsASCII(t *testing.T) {
	cases := []struct {
		name     string
		password string
		result   bool
	}{
		{"case 1", "aá", false},
		{"case 2", "abcde", true},
		{"case 3", "1ç1", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := domain.NewPassword(tc.password).IsASCII()
			if result != tc.result {
				t.Errorf("esperado %t, retorntado %t", tc.result, result)
			}
		})
	}
}
