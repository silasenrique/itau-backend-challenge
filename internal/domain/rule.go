package domain

const (
	WarningPassLowerInput   = "a senha deve conter ao menos uma letra minuscula"
	WarningPassNumberInput  = "a senha deve conter ao menos um numero"
	WarningPassSpecialInput = "a senha deve conter ao menos um caractere especial (!@#$%^&*()-+)"
	WarningPassUpperInput   = "a senha deve conter ao menos uma letra maiuscula"
	WarningPassSpaceInput   = "a senha nao pode conter espacos"
	WarningPassLengthSize   = "a senha deve ter no mínimo 9 caracteres"
	WarningPassRepeatRune   = "a senha nao pode conter caracteres repetidos"
	WarningNoASCIIChar      = "encontrado caracteres que nao ASCII"
)

type Requirements struct {
	Size     bool
	Special  bool
	Numbers  bool
	Space    bool
	Repeated bool
	Lower    bool
	Upper    bool
}

func (r *Requirements) PassRequirements() *ValidateResult {
	result := &ValidateResult{}

	if !r.Upper {
		result.Warning = append(result.Warning, WarningPassUpperInput)
	}

	if !r.Lower {
		result.Warning = append(result.Warning, WarningPassLowerInput)
	}

	if !r.Special {
		result.Warning = append(result.Warning, WarningPassSpecialInput)
	}

	if !r.Numbers {
		result.Warning = append(result.Warning, WarningPassNumberInput)
	}

	if r.Space {
		result.Warning = append(result.Warning, WarningPassSpaceInput)
	}

	if r.Repeated {
		result.Warning = append(result.Warning, WarningPassRepeatRune)
	}

	if !r.Size {
		result.Warning = append(result.Warning, WarningPassLengthSize)
	}

	if len(result.Warning) == 0 {
		result.Result = true
	}

	return result
}
