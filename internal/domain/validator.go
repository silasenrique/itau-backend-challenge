package domain

type PasswordValidator interface {
	Validate(password *Password) *ValidateResult
}
