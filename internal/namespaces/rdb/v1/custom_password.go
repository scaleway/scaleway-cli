package rdb

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/args"
)

// Keep password literal for backward compatibility, including a leading @.
func addPasswordFileArg(c *core.Command) {
	password := c.ArgSpecs.GetByName("password")
	password.Required = false
	password.OneOfGroup = "password-source"
	c.ArgSpecs.AddBefore("password", &core.ArgSpec{
		Name:       "password-file",
		Short:      "Read the password from @/path/to/file or - (stdin) without trimming. Mutually exclusive with password. Avoid debug mode",
		OneOfGroup: "password-source",
	})
	validate := c.ValidateFunc
	if validate == nil {
		validate = core.DefaultCommandValidateFunc()
	}
	c.ValidateFunc = func(ctx context.Context, cmd *core.Command, request any, raw args.RawArgs) error {
		if raw.Has("password-file") && raw.Has("password") {
			return core.ArgumentConflictError("password-file", "password")
		}

		return validate(ctx, cmd, request, raw)
	}
}

func readPasswordFile(ctx context.Context, source string) (string, error) {
	var data []byte
	var err error
	switch {
	case source == "-":
		stdin := core.ExtractStdin(ctx)
		if stdin == nil {
			return "", errors.New("standard input is unavailable")
		}
		data, err = io.ReadAll(stdin)
		if err != nil {
			return "", fmt.Errorf("could not read standard input: %w", err)
		}
	case strings.HasPrefix(source, "@"):
		data, err = os.ReadFile(source[1:])
		if err != nil {
			return "", fmt.Errorf("could not open requested file: %w", err)
		}
	default:
		return "", errors.New("password-file requires @/path/to/file or - for stdin")
	}
	if len(data) == 0 {
		return "", errors.New("password-file is empty")
	}

	return string(data), nil
}
