package cmd

//spellchecker:words bytes exec runtime strings testing ggman internal
import (
	"bytes"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"go.tkw01536.de/ggman/internal/env"
)

//spellchecker:words ggcd nosec COMPREPLY CWORD compdef gitforge githost

func TestBashRepoCompletion(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("skipping bash completion tests on windows")
	}
	bashPath, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not found in PATH")
	}

	tests := []struct {
		name       string
		script     string
		wantStdout string
	}{
		{
			name: "multiple repositories are returned as separate entries",
			script: `
ggman() {
	printf 'gitforge.example/hello/world\ngithost.example/hello/world\nworld\n:4\n'
}
COMP_CWORD=1
COMP_WORDS=(ggcd "")
COMPREPLY=()
__ggman_complete_repo
printf 'count=%d\n' "${#COMPREPLY[@]}"
printf '%s\n' "${COMPREPLY[@]}"
`,
			wantStdout: "count=3\ngitforge.example/hello/world\ngithost.example/hello/world\nworld\n",
		},
		{
			name: "filters by current word prefix",
			script: `
ggman() {
	if [[ "$1" == "__completeNoDesc" && "$2" == "--for" && "$3" == "wor" ]]; then
		printf 'world\n:4\n'
	fi
}
COMP_CWORD=1
COMP_WORDS=(ggcd "wor")
COMPREPLY=()
__ggman_complete_repo
printf 'count=%d\n' "${#COMPREPLY[@]}"
printf '%s\n' "${COMPREPLY[@]}"
`,
			wantStdout: "count=1\nworld\n",
		},
		{
			name: "does not complete second argument",
			script: `
ggman() { echo "should not be called" >&2; return 1; }
COMP_CWORD=2
COMP_WORDS=(ggcd "world" "")
COMPREPLY=()
__ggman_complete_repo
printf 'count=%d\n' "${#COMPREPLY[@]}"
`,
			wantStdout: "count=0\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fullScript := bashRepoCompletion + "\n" + tt.script
			var stdout, stderr bytes.Buffer
			cmd := exec.CommandContext(t.Context(), bashPath, "-c", fullScript) /* #nosec G204 -- test harness */
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			if err := cmd.Run(); err != nil {
				t.Fatalf("bash failed: %v (stderr=%q)", err, stderr.String())
			}
			if stderr.String() != "" {
				t.Errorf("stderr = %q, want empty", stderr.String())
			}
			if stdout.String() != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", stdout.String(), tt.wantStdout)
			}
		})
	}
}

func TestZshRepoCompletion(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("skipping zsh completion tests on windows")
	}
	zshPath, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh not found in PATH")
	}

	tests := []struct {
		name       string
		script     string
		wantStdout string
	}{
		{
			name: "multiple repositories with descriptions are separate entries",
			script: `
ggman() {
	printf 'gitforge.example/hello/world\nhello/world\t2 repositories\nrepo\tserver.com/user/repo\n:4\n'
}
_describe() {
	local arr="$2"
	printf 'count=%d\n' "${#${(@P)arr}}"
	printf '%s\n' "${(@P)arr}"
}
CURRENT=2
words=(ggcd "")
_ggman_repo
`,
			wantStdout: "count=3\ngitforge.example/hello/world\nhello/world:2 repositories\nrepo:server.com/user/repo\n",
		},
		{
			name: "delegates to _files on directive :0",
			script: `
ggman() { printf ':0\n'; }
_files() { echo "FILES"; }
_describe() { echo "UNEXPECTED_DESCRIBE"; }
CURRENT=2
words=(ggcd "./foo")
_ggman_repo
`,
			wantStdout: "FILES\n",
		},
		{
			name: "does not complete second argument",
			script: `
ggman() { echo "should not be called" >&2; return 1; }
_describe() { echo "UNEXPECTED_DESCRIBE"; }
CURRENT=3
words=(ggcd "world" "")
_ggman_repo
`,
			wantStdout: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fullScript := "compdef() {}\n" + zshRepoCompletion + "\n" + tt.script
			var stdout, stderr bytes.Buffer
			cmd := exec.CommandContext(t.Context(), zshPath, "-f", "-c", fullScript) /* #nosec G204 -- test harness */
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			if err := cmd.Run(); err != nil {
				t.Fatalf("zsh failed: %v (stderr=%q)", err, stderr.String())
			}
			if stderr.String() != "" {
				t.Errorf("stderr = %q, want empty", stderr.String())
			}
			if stdout.String() != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", stdout.String(), tt.wantStdout)
			}
		})
	}
}

func TestCompletionScriptSyntax(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("skipping POSIX shell syntax checks on windows")
	}

	root := NewCommand(t.Context(), env.Parameters{})

	for _, shell := range []string{"bash", "zsh"} {
		t.Run(shell, func(t *testing.T) {
			t.Parallel()

			shellPath, err := exec.LookPath(shell)
			if err != nil {
				t.Skipf("%s not found in PATH", shell)
			}

			var script bytes.Buffer
			switch shell {
			case "bash":
				err = genBashCompletionWithShellRC(root, &script)
			case "zsh":
				err = genZshCompletionWithShellRC(root, &script)
			}
			if err != nil {
				t.Fatalf("generating %s completion failed: %v", shell, err)
			}

			var stderr bytes.Buffer
			cmd := exec.CommandContext(t.Context(), shellPath, "-n") /* #nosec G204 -- test harness */
			cmd.Stdin = strings.NewReader(script.String())
			cmd.Stderr = &stderr
			if err := cmd.Run(); err != nil {
				t.Errorf("%s -n failed: %v (stderr=%q)", shell, err, stderr.String())
			}
		})
	}
}
