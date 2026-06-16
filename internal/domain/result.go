package domain

type ValidateResult struct {
	Result  bool     `json:"result"`
	Warning []string `json:"warning,omitempty"`
}
