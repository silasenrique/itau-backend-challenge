package validators

type PasswordValidator interface {
	Validate(password string) *ValidateResult
}
