package validators

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/silasenrique/pass/internal/domain"
)

type UnicodeValidate struct{}

func NewUnicodeValidate() *UnicodeValidate {
	return &UnicodeValidate{}
}

func (u *UnicodeValidate) Validate(password *domain.Password) *domain.ValidateResult {
	rule := &domain.Requirements{}

	if !password.IsASCII() {
		return &domain.ValidateResult{
			Result:  false,
			Warning: []string{domain.WarningNoASCIIChar},
		}
	}

	for _, r := range password.Value {
		if r >= 'A' && r <= 'Z' {
			rule.Upper = true
		} else if r >= 'a' && r <= 'z' {
			rule.Lower = true
		} else if r >= '0' && r <= '9' {
			rule.Numbers = true
		} else if strings.ContainsRune(specialStrings, r) {
			rule.Special = true
		} else if unicode.IsSpace(r) {
			rule.Space = true
		}
	}

	rule.Repeated = password.ContainRepeatedRune()
	rule.Size = utf8.RuneCountInString(password.Value) >= 9

	return rule.PassRequirements()
}
