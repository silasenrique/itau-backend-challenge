package validators

import (
	"fmt"
	"regexp"

	"github.com/silasenrique/pass/internal/domain"
)

const specialStrings = `!@#$%^&*()-+`

type RegexValidate struct {
	matchNumber  *regexp.Regexp
	matchLower   *regexp.Regexp
	matchUpper   *regexp.Regexp
	matchSpecial *regexp.Regexp
	matchSpace   *regexp.Regexp
	matchSize    *regexp.Regexp
}

func NewRegexValidate() *RegexValidate {
	return &RegexValidate{
		matchNumber:  regexp.MustCompile("[0-9]"),
		matchLower:   regexp.MustCompile("[a-z]"),
		matchUpper:   regexp.MustCompile("[A-Z]"),
		matchSpecial: regexp.MustCompile(fmt.Sprintf(`[%s]`, specialStrings)),
		matchSpace:   regexp.MustCompile(`\s`),
		matchSize:    regexp.MustCompile("^.{9,}$"),
	}
}

func (v *RegexValidate) Validate(password *domain.Password) *domain.ValidateResult {
	rule := &domain.Requirements{}

	if !password.IsASCII() {
		return &domain.ValidateResult{
			Result:  false,
			Warning: []string{domain.WarningNoASCIIChar},
		}
	}

	rule.Upper = v.matchUpper.MatchString(password.Value)
	rule.Lower = v.matchLower.MatchString(password.Value)
	rule.Special = v.matchSpecial.MatchString(password.Value)
	rule.Numbers = v.matchNumber.MatchString(password.Value)
	rule.Space = v.matchSpace.MatchString(password.Value)
	rule.Size = v.matchSize.MatchString(password.Value)
	rule.Repeated = password.ContainRepeatedRune()

	return rule.PassRequirements()
}
