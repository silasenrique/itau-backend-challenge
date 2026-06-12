package validators

import (
	"unicode"
)

type ValidateResult struct {
	Result  bool     `json:"result"`
	Warning []string `json:"warning,omitempty"`
}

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
		} else if unicode.IsSymbol(r) || unicode.IsPunct(r) {
			specialScore++
		} else if unicode.IsDigit(r) {
			numberScore++
		} else if unicode.IsSpace(r) {
			spaceScore = true
		}

		if _, ok := rept[r]; !ok {
			rept[r] = rept[r] + 1
		} else {
			repeatScore = true
		}
	}

	if upperScore == 0 {
		result.Warning = append(result.Warning, ErrPassUpperInput.Error())
	}

	if lowerScore == 0 {
		result.Warning = append(result.Warning, ErrPassLowerInput.Error())
	}

	if specialScore == 0 {
		result.Warning = append(result.Warning, ErrPassSpecialInput.Error())
	}

	if numberScore == 0 {
		result.Warning = append(result.Warning, ErrPassNumberInput.Error())
	}

	if spaceScore {
		result.Warning = append(result.Warning, ErrPassSpaceInput.Error())
	}

	if repeatScore {
		result.Warning = append(result.Warning, ErrPassRepeatRune.Error())
	}

	if len(password) < 9 {
		result.Warning = append(result.Warning, ErrPassLengthSize.Error())
	}

	if len(result.Warning) == 0 {
		result.Result = true
	}

	return result
}
