package passwordgenerator

import "github.com/scaleway/scaleway-cli/v2/core"

// ConfigureArg documents automatic generation for a required API password.
func ConfigureArg(arg *core.ArgSpec) {
	arg.Required = false
	arg.Short += ". Leave empty to generate a password."
}

// Generate returns a 21-character password (mixed case, digits, symbols).
func Generate() (string, error) {
	return GeneratePassword(defaultLength, 1, 1, 1, 1)
}

const defaultLength = 21

// Resolve returns password as-is when set, otherwise generates one.
func Resolve(password string) (string, error) {
	if password != "" {
		return password, nil
	}

	return Generate()
}

// ResolvePtr returns password as-is when set, otherwise generates one.
func ResolvePtr(password *string) (*string, error) {
	if password != nil && *password != "" {
		return password, nil
	}

	pwd, err := Generate()
	if err != nil {
		return nil, err
	}

	return &pwd, nil
}
