package cmd

//spellchecker:words bytes errors exec path filepath runtime strings testing ggman internal mockenv
import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"go.tkw01536.de/ggman/internal/mockenv"
)

//spellchecker:words shellrc ggdo ggcd ggcode ggcursor ggagy agy ggshow ggclone STARTDIR nosec esac mksh yash busybox

func TestCommandShellRC(t *testing.T) {
	t.Parallel()

	mock := mockenv.NewMockEnv(t)

	code, stdout, stderr := mock.Run(t, nil, NewCommand, "", "", "shellrc")
	if code != 0 {
		t.Errorf("Code = %d, wantCode = %d", code, 0)
	}
	if stdout != shellrcSh {
		t.Errorf("Got stdout = %s, expected = %s", stdout, shellrcSh)
	}
	if stderr != "" {
		t.Errorf("Got stderr = %s, expected = %s", stderr, "")
	}
}

func TestShellRCFunctions(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("skipping POSIX shell tests on windows")
	}

	tmpDir := t.TempDir()
	// Resolve symlinks (e.g. /var -> /private/var on macOS) so pwd matches.
	if resolved, err := filepath.EvalSymlinks(tmpDir); err == nil {
		tmpDir = resolved
	}

	rcFile := filepath.Join(tmpDir, "shellrc.sh")
	if err := os.WriteFile(rcFile, []byte(shellrcSh), 0600); err != nil {
		t.Fatalf("WriteFile(shellrc.sh) error = %v", err)
	}

	startDir := filepath.Join(tmpDir, "start")
	targetDir := filepath.Join(tmpDir, "target")
	binDir := filepath.Join(tmpDir, "bin")
	for _, dir := range []string{startDir, targetDir, binDir} {
		if err := os.MkdirAll(dir, 0750); err != nil {
			t.Fatalf("MkdirAll(%q) error = %v", dir, err)
		}
	}
	agyStub := filepath.Join(binDir, "agy-ide")
	if err := os.WriteFile(agyStub, []byte("#!/bin/sh\nprintf 'agy-ide:%s\\n' \"$*\"\n"), 0700); err != nil { /* #nosec G306 -- test executable stub */
		t.Fatalf("WriteFile(%q) error = %v", agyStub, err)
	}

	tests := []struct {
		name       string
		preSource  string
		script     string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{
			name: "ggdo runs command and does not clobber REPO",
			script: `
REPO=keep
ggman () { echo "$TARGET"; }
ggdo world printf 'got:%s\n'
printf 'REPO=%s\n' "$REPO"
printf 'UNSET=%s\n' "${_ggman_repo-unset}"
`,
			wantCode:   0,
			wantStdout: targetDir + "\ngot:" + targetDir + "\nREPO=keep\nUNSET=unset\n",
			wantStderr: "",
		},
		{
			name: "ggdo preserves exit code and keeps stderr separate",
			script: `
ggman () { echo "lookup failed" >&2; return 6; }
ggdo missing echo
`,
			wantCode:   6,
			wantStdout: "",
			wantStderr: "lookup failed\n",
		},
		{
			name:       "ggdo requires at least 2 arguments",
			script:     `ggdo only-one`,
			wantCode:   1,
			wantStdout: "",
			wantStderr: "Usage: gg <pattern> <command> [args...]\n",
		},
		{
			name: "ggcd with pattern changes directory",
			script: `
ggman () { echo "$TARGET"; }
ggcd world && pwd
`,
			wantCode:   0,
			wantStdout: targetDir + "\n" + targetDir + "\n",
			wantStderr: "",
		},
		{
			name: "ggcd without arguments uses ggman here",
			script: `
ggman () {
	if [ "$1" = "here" ]; then
		echo "$TARGET"
		return 0
	fi
	return 99
}
ggcd && pwd
`,
			wantCode:   0,
			wantStdout: targetDir + "\n" + targetDir + "\n",
			wantStderr: "",
		},
		{
			name:       "ggcode with no arguments prints usage",
			script:     `ggcode`,
			wantCode:   1,
			wantStdout: "",
			wantStderr: "Usage: ggcode <pattern> [args...]\n",
		},
		{
			name: "ggcode forwards pattern and extra arguments",
			script: `
PATTERN=keep
ggman () { echo "$TARGET"; }
code () { printf 'code:%s\n' "$*"; }
ggcode world --new-window
printf 'PATTERN=%s\n' "$PATTERN"
`,
			wantCode:   0,
			wantStdout: targetDir + "\ncode:--new-window " + targetDir + "\nPATTERN=keep\n",
			wantStderr: "",
		},
		{
			name:       "ggcursor with no arguments prints usage",
			script:     `ggcursor`,
			wantCode:   1,
			wantStdout: "",
			wantStderr: "Usage: ggcursor <pattern> [args...]\n",
		},
		{
			name:       "ggagy with no arguments prints usage",
			script:     `ggagy`,
			wantCode:   1,
			wantStdout: "",
			wantStderr: "Usage: ggagy <pattern> [args...]\n",
		},
		{
			name: "ggagy forwards pattern and extra arguments",
			script: `
PATTERN=keep
ggman () { echo "$TARGET"; }
ggagy world --new-window
printf 'PATTERN=%s\n' "$PATTERN"
`,
			wantCode:   0,
			wantStdout: targetDir + "\nagy-ide:--new-window " + targetDir + "\nPATTERN=keep\n",
			wantStderr: "",
		},
		{
			name: "ggshow runs git show without changing directory",
			script: `
ggman () { echo "$TARGET"; }
git () { printf 'git:%s\n' "$*"; }
ggshow world && pwd
`,
			wantCode:   0,
			wantStdout: "git:-C " + targetDir + " show --no-patch .\n" + startDir + "\n",
			wantStderr: "",
		},
		{
			name: "ggclone with existing repo skips clone and handles flags before url",
			script: `
DEST=keep
ggman () {
	case "$1" in
		--no-fuzzy-filter)
			if [ "$2" = "--for" ] && [ "$3" = "https://gitforge.example/hello/world.git" ]; then
				echo "$TARGET"
				return 0
			fi
			return 98
			;;
		clone)
			echo "should not clone" >&2
			return 99
			;;
	esac
}
ggclone --exact-url https://gitforge.example/hello/world.git && pwd
printf 'DEST=%s\n' "$DEST"
`,
			wantCode:   0,
			wantStdout: targetDir + "\n" + targetDir + "\nDEST=keep\n",
			wantStderr: "",
		},
		{
			name: "ggclone with missing repo clones and cds with flags before url",
			script: `
ggman () {
	case "$1" in
		--no-fuzzy-filter)
			return 0
			;;
		clone)
			printf 'cloned:%s\n' "$*"
			return 0
			;;
		where)
			if [ "$2" = "https://gitforge.example/hello/world.git" ]; then
				echo "$TARGET"
				return 0
			fi
			return 97
			;;
	esac
}
ggclone --exact-url https://gitforge.example/hello/world.git && pwd
`,
			wantCode:   0,
			wantStdout: "cloned:clone --exact-url https://gitforge.example/hello/world.git\n" + targetDir + "\n" + targetDir + "\n",
			wantStderr: "",
		},
		{
			name:       "ggclone with no arguments prints usage",
			script:     `ggclone`,
			wantCode:   1,
			wantStdout: "",
			wantStderr: "Usage: ggclone [flags...] <url> [-- git-args...]\n",
		},
		{
			name:       "gg alias does not override existing gg",
			preSource:  `gg () { echo "existing"; }`,
			script:     `gg`,
			wantCode:   0,
			wantStdout: "existing\n",
			wantStderr: "",
		},
	}

	shells := []struct {
		name string
		bin  string
		args []string
	}{
		{"sh", "sh", []string{"-c"}},
		{"bash", "bash", []string{"-c"}},
		{"dash", "dash", []string{"-c"}},
		{"zsh", "zsh", []string{"-c"}},
		{"ksh", "ksh", []string{"-c"}},
		{"mksh", "mksh", []string{"-c"}},
		{"ash", "ash", []string{"-c"}},
		{"yash", "yash", []string{"-c"}},
		{"osh", "osh", []string{"-c"}},
		{"busybox", "busybox", []string{"sh", "-c"}},
	}
	for _, shell := range shells {
		t.Run(shell.name, func(t *testing.T) {
			t.Parallel()

			shellPath, err := exec.LookPath(shell.bin)
			if err != nil {
				t.Skipf("%s not found in PATH", shell.bin)
			}

			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					t.Parallel()

					fullScript := strings.Join([]string{
						tt.preSource,
						`. "$SHELLRC"`,
						tt.script,
					}, "\n")

					var stdout, stderr bytes.Buffer
					args := make([]string, 0, len(shell.args)+1)
					args = append(args, shell.args...)
					args = append(args, fullScript)
					cmd := exec.CommandContext(t.Context(), shellPath, args...) /* #nosec G204 -- test harness */
					cmd.Dir = startDir
					cmd.Env = append(os.Environ(),
						"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
						"PWD="+startDir,
						"SHELLRC="+rcFile,
						"TARGET="+targetDir,
						"STARTDIR="+startDir,
					)
					cmd.Stdout = &stdout
					cmd.Stderr = &stderr

					err := cmd.Run()
					gotCode := 0
					if err != nil {
						if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
							gotCode = exitErr.ExitCode()
						} else {
							t.Fatalf("cmd.Run() unexpected error = %v", err)
						}
					}

					if gotCode != tt.wantCode {
						t.Errorf("exit code = %d, want %d (stdout=%q, stderr=%q)", gotCode, tt.wantCode, stdout.String(), stderr.String())
					}
					if stdout.String() != tt.wantStdout {
						t.Errorf("stdout = %q, want %q", stdout.String(), tt.wantStdout)
					}
					if stderr.String() != tt.wantStderr {
						t.Errorf("stderr = %q, want %q", stderr.String(), tt.wantStderr)
					}
				})
			}
		})
	}
}
