package domain

type Password struct {
	Value string `json:"password"`
}

func NewPassword(value string) *Password {
	return &Password{value}
}

func (p *Password) ContainRepeatedRune() bool {
	rept := make(map[rune]struct{})
	repeated := false
	for _, r := range p.Value {
		if _, ok := rept[r]; ok {
			return true
		}

		rept[r] = struct{}{}
	}

	return repeated
}

func (p *Password) IsASCII() bool {
	for _, r := range p.Value {
		if r > 127 {
			return false
		}
	}

	return true
}
