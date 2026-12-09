package cmd_test

//spellchecker:words exec slices strings testing github cobra ggman internal mockenv
import (
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"go.tkw01536.de/ggman/internal/cmd"
	"go.tkw01536.de/ggman/internal/env"
	"go.tkw01536.de/ggman/internal/mockenv"
)

//spellchecker:words GGROOT

// This test invokes all commands with the --help flag.
func Test_NewCommand(t *testing.T) {
	t.Parallel()

	// find all the commands that have flag parsing enabled
	root := cmd.NewCommand(t.Context(), env.Parameters{})
	commands := findCommands(root, func(cmd *cobra.Command) bool {
		return !cmd.DisableFlagParsing
	})

	// run each of the commands with the --help flag
	for _, argv := range commands {
		t.Run(strings.Join(argv, " "), func(t *testing.T) {
			t.Parallel()

			mock := mockenv.NewMockEnv(t)

			code, _, _ := mock.Run(t, nil, cmd.NewCommand, "", "", append(argv[1:], "--help")...)
			if code != 0 {
				t.Errorf("command %q failed with code %d", strings.Join(argv, " "), code)
			}
		})
	}
}

func findCommands(cmd *cobra.Command, include func(cmd *cobra.Command) bool) (commands [][]string) {
	var walkTree func(cmd *cobra.Command, path []string)
	walkTree = func(cmd *cobra.Command, path []string) {
		us := slices.Clone(path)
		us = append(us, cmd.Name())

		if include(cmd) {
			commands = append(commands, us)
		}

		for _, sub := range cmd.Commands() {
			walkTree(sub, us)
		}
	}
	walkTree(cmd, nil)
	return
}

func TestCommandAliases(t *testing.T) {
	t.Parallel()

	mock := mockenv.NewMockEnv(t)
	mock.Clone(t.Context(), "https://gitforge.example/hello/world.git", "gitforge.example", "hello", "world")
	mock.Clone(t.Context(), "https://githost.example/hello/world.git", "githost.example", "hello", "world")

	tests := []struct {
		name       string
		args       []string
		wantCode   uint8
		wantStdout string
		wantStderr string
	}{
		{
			name:       "root alias prints GGROOT",
			args:       []string{"root"},
			wantCode:   0,
			wantStdout: "${GGROOT}\n",
			wantStderr: "",
		},
		{
			name:       "comps alias prints URL components",
			args:       []string{"comps", "https://gitforge.example/hello/world.git"},
			wantCode:   0,
			wantStdout: "gitforge.example\nhello\nworld\n",
			wantStderr: "",
		},
		{
			name:       "for alias filters repositories",
			args:       []string{"for", "^gitforge.example", "ls"},
			wantCode:   0,
			wantStdout: "${GGROOT gitforge.example hello world}\n",
			wantStderr: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			code, stdout, stderr := mock.Run(t, nil, cmd.NewCommand, "", "", tt.args...)
			if code != tt.wantCode {
				t.Errorf("Code = %d, wantCode = %d", code, tt.wantCode)
			}
			mock.AssertOutput(t, "Stdout", stdout, tt.wantStdout)
			mock.AssertOutput(t, "Stderr", stderr, tt.wantStderr)
		})
	}

	t.Run("git alias executes native git in repositories", func(t *testing.T) {
		t.Parallel()

		if _, err := exec.LookPath("git"); err != nil {
			t.Skip("git not found in PATH")
		}

		code, stdout, stderr := mock.Run(t, nil, cmd.NewCommand, "", "", "git", "rev-parse", "--is-inside-work-tree")
		if code != 0 {
			t.Errorf("Code = %d, wantCode = 0 (stderr=%q)", code, stderr)
		}
		mock.AssertOutput(t, "Stdout", stdout, "true\ntrue\n")
		mock.AssertOutput(t, "Stderr", stderr, "${GGROOT gitforge.example hello world}\n${GGROOT githost.example hello world}\n")
	})
}
