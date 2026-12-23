package core_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/args"
	"github.com/scaleway/scaleway-cli/v2/internal/testhelpers"
	"github.com/stretchr/testify/assert"
)

type testType struct {
	NameID string
	Tag    string
}

type testStreamArgs struct {
	Stream bool
}

type testStreamRow struct {
	ID      string `json:"id"`
	Message string `json:"message"`
}

func (r testStreamRow) HumanTable() any {
	return []testStreamRow{r}
}

type testDate struct {
	Date *time.Time
}

type testAcceptMultiPositionalArgsType struct {
	NameIDs []string
	Tag     string
}

func testGetCommands() *core.Commands {
	return core.NewCommands(
		&core.Command{
			Namespace:            "test",
			Resource:             "stream",
			AllowAnonymousClient: true,
			ArgsType:             reflect.TypeFor[testStreamArgs](),
			ArgSpecs:             core.ArgSpecs{core.StreamArgSpec()},
			Run: func(_ context.Context, _ any) (any, error) {
				return "run", nil
			},
			StreamFunc: func(_ context.Context, _ any, emit func(any) error) error {
				// The colored ID occupies four terminal cells. The next row must stay aligned.
				for _, row := range []testStreamRow{
					{ID: "\x1b[31m東京\x1b[0m", Message: "first\ncontinued"},
					{ID: "b", Message: "second message"},
					{ID: "c", Message: "third"},
				} {
					err := emit(row)
					if err != nil {
						return err
					}
				}

				return nil
			},
		},
		&core.Command{
			Namespace: "test",
			ArgSpecs: core.ArgSpecs{
				{
					Name: "name-id",
				},
			},
			AllowAnonymousClient: true,
			ArgsType:             reflect.TypeFor[testType](),
			Run: func(_ context.Context, _ any) (i any, e error) {
				return "", nil
			},
		},
		&core.Command{
			Namespace: "test",
			Resource:  "positional",
			ArgSpecs: core.ArgSpecs{
				{
					Name:       "name-id",
					Positional: true,
				},
				{
					Name: "tag",
				},
			},
			AllowAnonymousClient: true,
			ArgsType:             reflect.TypeFor[testType](),
			Run: func(_ context.Context, argsI any) (i any, e error) {
				return argsI, nil
			},
		},
		&core.Command{
			Namespace: "test",
			Resource:  "multi-positional",
			ArgSpecs: core.ArgSpecs{
				{
					Name:       "name-ids",
					Positional: true,
				},
				{
					Name: "tag",
				},
			},
			AcceptMultiplePositionalArgs: true,
			AllowAnonymousClient:         true,
			ArgsType:                     reflect.TypeFor[testAcceptMultiPositionalArgsType](),
			Run: func(_ context.Context, argsI any) (i any, e error) {
				return argsI, nil
			},
		},
		&core.Command{
			Namespace:            "test",
			Resource:             "raw-args",
			ArgsType:             reflect.TypeFor[args.RawArgs](),
			AllowAnonymousClient: true,
			Run: func(_ context.Context, argsI any) (i any, e error) {
				rawArgs := *argsI.(*args.RawArgs)

				return strings.Join(rawArgs, " "), nil
			},
		},
		&core.Command{
			Namespace:            "test",
			Resource:             "date",
			ArgsType:             reflect.TypeFor[testDate](),
			AllowAnonymousClient: true,
			Run: func(_ context.Context, argsI any) (i any, e error) {
				a := argsI.(*testDate)

				return a.Date, nil
			},
		},
		&core.Command{
			// No ArgsType, as generated for API methods without a request type.
			Namespace:            "test",
			Resource:             "no-args-type",
			AllowAnonymousClient: true,
			Run: func(_ context.Context, _ any) (i any, e error) {
				return "ok", nil
			},
		},
	)
}

func Test_handleUnmarshalErrors(t *testing.T) {
	t.Run("underscore", core.Test(&core.TestConfig{
		Commands: testGetCommands(),
		Cmd:      "scw test name_id",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(1),
			core.TestCheckError(&core.CliError{
				Err: errors.New(
					"invalid argument 'name_id': arg name must only contain lowercase letters, numbers or dashes",
				),
				Hint: "Valid arguments are: name-id",
			}),
		),
	}))

	t.Run("value only", core.Test(&core.TestConfig{
		Commands: testGetCommands(),
		Cmd:      "scw test ubuntu_focal",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(1),
			core.TestCheckError(&core.CliError{
				Err: errors.New(
					"invalid argument 'ubuntu_focal': arg name must only contain lowercase letters, numbers or dashes",
				),
				Hint: "Valid arguments are: name-id",
			}),
		),
	}))

	t.Run("relative date", core.Test(&core.TestConfig{
		Commands: testGetCommands(),
		Cmd:      "scw test date date=+3R",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(1),
			core.TestCheckError(&core.CliError{
				Message: "could not parse +3R as either an absolute time (RFC3339) nor a relative time (+/-)RFC3339",
				Details: `Absolute time error: parsing time "+3R" as "2006-01-02T15:04:05Z07:00": cannot parse "+3R" as "2006"
Relative time error: unknown unit in duration: "R"
`,
				Err:  errors.New("date parsing error: +3R"),
				Hint: "Run `scw help date` to learn more about date parsing",
			}),
		),
	}))
}

func Test_RawArgs(t *testing.T) {
	t.Run("Simple", core.Test(&core.TestConfig{
		Commands: testGetCommands(),
		Cmd:      "scw test raw-args -- blabla",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			core.TestCheckStdout("blabla\n"),
		),
	}))
	t.Run("Multiple", core.Test(&core.TestConfig{
		Commands: testGetCommands(),
		Cmd:      "scw test raw-args -- blabla foo bar",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			core.TestCheckStdout("blabla foo bar\n"),
		),
	}))
}

func Test_NoArgsType(t *testing.T) {
	t.Run("nil-args-type", core.Test(&core.TestConfig{
		Commands: testGetCommands(),
		Cmd:      "scw test no-args-type",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			core.TestCheckStdout("ok\n"),
		),
	}))
}

func Test_Stream(t *testing.T) {
	// Bootstrap replaces the process-wide logger and interactive output on each run.
	t.Run("WithoutArg", core.Test(&core.TestConfig{
		DisableParallel: true,
		Commands:        testGetCommands(),
		Cmd:             "scw test stream",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			core.TestCheckStdout("run\n"),
		),
	}))
	commands := testGetCommands()
	testhelpers.LimitStream(commands.MustFind("test", "stream"), 2)
	t.Run("PrintsEachBatchAndExitsCleanly", core.Test(&core.TestConfig{
		DisableParallel: true,
		Commands:        commands.Copy(),
		Cmd:             "scw test stream stream=true",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			core.TestCheckStdout(
				"ID    MESSAGE\n\x1b[31m東京\x1b[0m  first\n      continued\nb     second message\n",
			),
		),
	}))
	t.Run("NoHeaders", core.Test(&core.TestConfig{
		DisableParallel: true,
		Commands:        commands.Copy(),
		Cmd:             "scw test stream stream=true --no-headers -o wide=Message",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			core.TestCheckStdout("first\ncontinued\nsecond message\n"),
		),
	}))
	t.Run("JSONLines", core.Test(&core.TestConfig{
		DisableParallel: true,
		Commands:        commands.Copy(),
		Cmd:             "scw test stream stream=true -o json",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			core.TestCheckStdout(`{"id":"\u001b[31m東京\u001b[0m","message":"first\ncontinued"}`+"\n"+
				`{"id":"b","message":"second message"}`+"\n"),
		),
	}))
	t.Run("YAMLDocuments", core.Test(&core.TestConfig{
		DisableParallel: true,
		Commands:        commands.Copy(),
		Cmd:             "scw test stream stream=true -o yaml",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			core.TestCheckStdout(
				"---\nid: \"\\e[31m東京\\e[0m\"\nmessage: |-\n  first\n  continued\n"+
					"---\nid: b\nmessage: second message\n",
			),
		),
	}))
}

func Test_PositionalArg(t *testing.T) {
	t.Run("Error", func(t *testing.T) {
		t.Run("Missing1", core.Test(&core.TestConfig{
			Commands: testGetCommands(),
			Cmd:      "scw test positional",
			Check: core.TestCheckCombine(
				core.TestCheckExitCode(1),
				core.TestCheckError(&core.CliError{
					Err:  errors.New("a positional argument is required for this command"),
					Hint: "Try running: scw test positional <name-id>",
				}),
			),
		}))

		t.Run("Missing2", core.Test(&core.TestConfig{
			Commands: testGetCommands(),
			Cmd:      "scw test positional tag=world",
			Check: core.TestCheckCombine(
				core.TestCheckExitCode(1),
				core.TestCheckError(&core.CliError{
					Err:  errors.New("a positional argument is required for this command"),
					Hint: "Try running: scw test positional <name-id> tag=world",
				}),
			),
		}))
	})

	t.Run("simple", core.Test(&core.TestConfig{
		Commands: testGetCommands(),
		Cmd:      "scw test positional plop",
		Check:    core.TestCheckExitCode(0),
	}))

	t.Run("simple2", core.Test(&core.TestConfig{
		Commands: testGetCommands(),
		Cmd:      "scw test positional name-id=plop tag=world",
		Check:    core.TestCheckExitCode(0),
	}))

	t.Run("simple3", core.Test(&core.TestConfig{
		Commands: testGetCommands(),
		Cmd:      "scw test positional tag=world name-id=plop",
		Check:    core.TestCheckExitCode(0),
	}))

	t.Run("simple4", core.Test(&core.TestConfig{
		Commands: testGetCommands(),
		Cmd:      "scw test positional plop name-id=plop",
		Check:    core.TestCheckExitCode(0),
	}))

	t.Run("full command", core.Test(&core.TestConfig{
		Commands: testGetCommands(),
		Cmd:      "scw test positional plop tag=world",
		Check:    core.TestCheckExitCode(0),
	}))

	t.Run("full command", core.Test(&core.TestConfig{
		Commands: testGetCommands(),
		Cmd:      "scw test positional -h",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			core.TestCheckGolden(),
		),
	}))

	t.Run("multi positional", core.Test(&core.TestConfig{
		Commands: testGetCommands(),
		Cmd:      "scw test positional tag=tag01 test1 test2",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			core.TestCheckGolden(),
		),
	}))

	t.Run("multi positional json", core.Test(&core.TestConfig{
		Commands: testGetCommands(),
		Cmd:      "scw test positional -o json tag=tag01 test1 test2",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			core.TestCheckGolden(),
		),
	}))
}

func Test_MultiPositionalArg(t *testing.T) {
	t.Run("multi-positional with one positional", core.Test(&core.TestConfig{
		Commands: testGetCommands(),
		Cmd:      "scw test multi-positional pos1 tag=tag1",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			core.TestCheckGolden(),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				res := ctx.Result.(*testAcceptMultiPositionalArgsType)
				assert.Len(t, res.NameIDs, 1)
				assert.Equal(t, "pos1", res.NameIDs[0])
				assert.Equal(t, "tag1", res.Tag)
			},
		),
	}))

	t.Run("multi-positional with multi positional", core.Test(&core.TestConfig{
		Commands: testGetCommands(),
		Cmd:      "scw test multi-positional pos1 pos2 pos3 tag=tag1",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			core.TestCheckGolden(),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				res := ctx.Result.(*testAcceptMultiPositionalArgsType)
				assert.Len(t, res.NameIDs, 3)
				assert.Equal(t, "pos1", res.NameIDs[0])
				assert.Equal(t, "pos2", res.NameIDs[1])
				assert.Equal(t, "pos3", res.NameIDs[2])
				assert.Equal(t, "tag1", res.Tag)
			},
		),
	}))

	t.Run("multi-positional with no positional", core.Test(&core.TestConfig{
		Commands: testGetCommands(),
		Cmd:      "scw test multi-positional tag=tag1",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(1),
			core.TestCheckError(&core.CliError{
				Err:  errors.New("a positional argument is required for this command"),
				Hint: "Try running: scw test multi-positional <name-ids> tag=tag1",
			}),
		),
	}))
}
