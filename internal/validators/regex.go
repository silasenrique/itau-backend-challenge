package validators

import (
	"regexp"
)

const specialStrings = `!@#$%^&*()\-+]`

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
		matchSpecial: regexp.MustCompile(specialStrings),
		matchSpace:   regexp.MustCompile("\n"),
		matchSize:    regexp.MustCompile("^.{9,}$"),
	}
}

func (v *RegexValidate) Validate(password string) *ValidateResult {
	result := &ValidateResult{}

	if !v.matchUpper.MatchString(password) {
		result.Warning = append(result.Warning, ErrPassUpperInput)
	}

	if !v.matchLower.MatchString(password) {
		result.Warning = append(result.Warning, ErrPassLowerInput)
	}

	if !v.matchSpecial.MatchString(password) {
		result.Warning = append(result.Warning, ErrPassSpecialInput)
	}

	if !v.matchNumber.MatchString(password) {
		result.Warning = append(result.Warning, ErrPassNumberInput)
	}

	if v.matchSpace.MatchString(password) {
		result.Warning = append(result.Warning, ErrPassSpaceInput)
	}

	if !v.matchSize.MatchString(password) {
		result.Warning = append(result.Warning, ErrPassLengthSize)
	}

	if len(result.Warning) == 0 {
		result.Result = true
	}

	return result
}
