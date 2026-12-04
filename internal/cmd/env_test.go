package cmd_test

//spellchecker:words slices strings testing github cobra ggman internal mockenv
import (
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"go.tkw01536.de/ggman/internal/cmd"
	"go.tkw01536.de/ggman/internal/env"
	"go.tkw01536.de/ggman/internal/mockenv"
)

//spellchecker:words workdir GGROOT ggroot

func TestCommandEnv(t *testing.T) {
	t.Parallel()

	mock := mockenv.NewMockEnv(t)

	tests := []struct {
		name    string
		workdir string
		args    []string

		wantCode   uint8
		wantStdout string
		wantStderr string
	}{
		{
			"list all variables",
			"",
			[]string{"env", "--list"},

			0,
			"GGROOT\nGIT\nPWD\n",
			"",
		},
		{
			"describe all variables",
			"",
			[]string{"env", "--describe"},

			0,
			"GGROOT: root folder all ggman repositories will be cloned to\nGIT: path to the native git\nPWD: current working directory\n",
			"",
		},

		{
			"show single variable",
			"",
			[]string{"env", "GGROOT"},

			0,
			"GGROOT=`${GGROOT}`\n",
			"",
		},
		{
			"show unknown variable",
			"",
			[]string{"env", "NOT_EXISTS"},

			4,
			"",
			"\"NOT_EXISTS\": failed to find environment variable\n",
		},
		{
			"list single variable",
			"",
			[]string{"env", "--list", "GGROOT"},

			0,
			"GGROOT\n",
			"",
		},
		{
			"list single variable (case-insensitive)",
			"",
			[]string{"env", "--list", "ggroot"},

			0,
			"GGROOT\n",
			"",
		},
		{
			"describe single variable",
			"",
			[]string{"env", "--describe", "GGROOT"},

			0,
			"GGROOT: root folder all ggman repositories will be cloned to\n",
			"",
		},
		{
			"raw single variable",
			"",
			[]string{"env", "--raw", "GGROOT"},

			0,
			"${GGROOT}\n",
			"",
		},
		{
			"more than one mode",
			"",
			[]string{"env", "--list", "--raw"},

			4,
			"",
			`at most one of "--raw", "--list" and "--describe" may be given` + "\n",
		},
		{
			"more than one mode (2)",
			"",
			[]string{"env", "--list", "--describe"},

			4,
			"",
			`at most one of "--raw", "--list" and "--describe" may be given` + "\n",
		},
		{
			"more than one mode (3)",
			"",
			[]string{"env", "--raw", "--describe"},

			4,
			"",
			`at most one of "--raw", "--list" and "--describe" may be given` + "\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			code, stdout, stderr := mock.Run(t, nil, cmd.NewCommand, tt.workdir, "", tt.args...)
			if code != tt.wantCode {
				t.Errorf("Code = %d, wantCode = %d", code, tt.wantCode)
			}
			mock.AssertOutput(t, "Stdout", stdout, tt.wantStdout)
			mock.AssertOutput(t, "Stderr", stderr, tt.wantStderr)
		})
	}
}

func TestCommandEnv_ValidArgsFunction(t *testing.T) {
	t.Parallel()

	envCmd := cmd.NewEnvCommand()
	allVars := env.GetUserVariables()

	wantAll := make([]cobra.Completion, 0, len(allVars))
	wantGG := make([]cobra.Completion, 0, len(allVars))
	wantWithoutGGROOT := make([]cobra.Completion, 0, len(allVars))
	for _, v := range allVars {
		c := cobra.CompletionWithDesc(v.Key, v.Description)
		wantAll = append(wantAll, c)
		if strings.HasPrefix(strings.ToLower(v.Key), "gg") {
			wantGG = append(wantGG, c)
		}
		if !strings.EqualFold(v.Key, "GGROOT") {
			wantWithoutGGROOT = append(wantWithoutGGROOT, c)
		}
	}

	tests := []struct {
		name       string
		args       []string
		toComplete string
		want       []cobra.Completion
	}{
		{
			name:       "all variables when empty",
			toComplete: "",
			want:       wantAll,
		},
		{
			name:       "case-insensitive prefix filter",
			toComplete: "gg",
			want:       wantGG,
		},
		{
			name:       "excludes already provided variables",
			args:       []string{"ggroot"},
			toComplete: "",
			want:       wantWithoutGGROOT,
		},
		{
			name:       "no matches",
			toComplete: "nonexistent",
			want:       []cobra.Completion{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, directive := envCmd.ValidArgsFunction(envCmd, tt.args, tt.toComplete)
			if directive != cobra.ShellCompDirectiveNoFileComp {
				t.Errorf("directive = %v, want %v", directive, cobra.ShellCompDirectiveNoFileComp)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got = %v, want %v", got, tt.want)
			}
		})
	}
}
