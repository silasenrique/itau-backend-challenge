package validators

const (
	ErrPassLowerInput   = "a senha deve conter ao menos uma letra minúscula"
	ErrPassNumberInput  = "a senha deve conter ao menos um número"
	ErrPassSpecialInput = "a senha deve conter ao menos um caractere especial (!@#$%^&*()-+)"
	ErrPassUpperInput   = "a senha deve conter ao menos uma letra maiúscula"
	ErrPassSpaceInput   = "a senha não pode conter espaços"
	ErrPassLengthSize   = "a senha deve ter no mínimo 9 caracteres"
	ErrPassRepeatRune   = "a senha não pode conter caracteres repetidos"
)
