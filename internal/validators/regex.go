package validators

import (
	"fmt"
	"regexp"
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

	rept := map[rune]int{}
	repeatScore := false
	for _, r := range password {
		if index, ok := rept[r]; !ok {
			rept[r] = index
		} else {
			repeatScore = true
		}
	}

	if repeatScore {
		result.Warning = append(result.Warning, ErrPassRepeatRune)
	}

	if len(result.Warning) == 0 {
		result.Result = true
	}

	return result
}
