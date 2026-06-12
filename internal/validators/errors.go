package validators

import "errors"

var (
	ErrPassLowerInput   = errors.New("é necessário informar pelo menos uma letra minuscula")
	ErrPassNumberInput  = errors.New("é necessário informar pelo menos um numero")
	ErrPassSpecialInput = errors.New("é necessário informar pelo menos um caractere especial")
	ErrPassUpperInput   = errors.New("é necessário informar pelo menos uma letra maiuscula")
	ErrPassSpaceInput   = errors.New("não é permitido colocar espaço na senha")
	ErrPassLengthSize   = errors.New("senha não contem caracteres suficientes!")
	ErrPassRepeatRune   = errors.New("não pode conter caracteres repetidos")
)
