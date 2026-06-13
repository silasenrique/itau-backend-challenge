package validators

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type UnicodeValidate struct{}

func NewUnicodeValidate() *UnicodeValidate {
	return &UnicodeValidate{}
}

func (u *UnicodeValidate) Validate(password string) *ValidateResult {
	result := &ValidateResult{}
	rept := map[rune]int{}

	var (
		upperScore   int
		lowerScore   int
		numberScore  int
		specialScore int
		spaceScore   bool
		repeatScore  bool
	)

	for _, r := range password {
		if unicode.IsUpper(r) {
			upperScore++
		} else if unicode.IsLower(r) {
			lowerScore++
		} else if strings.ContainsRune(specialStrings, r) {
			specialScore++
		} else if unicode.IsDigit(r) {
			numberScore++
		} else if unicode.IsSpace(r) {
			spaceScore = true
		}

		if index, ok := rept[r]; !ok {
			rept[r] = index
		} else {
			repeatScore = true
		}
	}

	if upperScore == 0 {
		result.Warning = append(result.Warning, ErrPassUpperInput)
	}

	if lowerScore == 0 {
		result.Warning = append(result.Warning, ErrPassLowerInput)
	}

	if specialScore == 0 {
		result.Warning = append(result.Warning, ErrPassSpecialInput)
	}

	if numberScore == 0 {
		result.Warning = append(result.Warning, ErrPassNumberInput)
	}

	if spaceScore {
		result.Warning = append(result.Warning, ErrPassSpaceInput)
	}

	if repeatScore {
		result.Warning = append(result.Warning, ErrPassRepeatRune)
	}

	if utf8.RuneCountInString(password) < 9 {
		result.Warning = append(result.Warning, ErrPassLengthSize)
	}

	if len(result.Warning) == 0 {
		result.Result = true
	}

	return result
}
