package cmd_test

//spellchecker:words runtime testing ggman internal mockenv
import (
	"fmt"
	"runtime"
	"testing"

	"go.tkw01536.de/ggman"
	"go.tkw01536.de/ggman/internal/cmd"
	"go.tkw01536.de/ggman/internal/mockenv"
)

func TestCommandVersion(t *testing.T) {
	t.Parallel()

	mock := mockenv.NewMockEnv(t)

	wantStdout := fmt.Sprintf("ggman %s\nGOOS=%s GOARCH=%s %s\n", ggman.BuildVersion, runtime.GOOS, runtime.GOARCH, runtime.Version())
	if hash, err := ggman.BuildHash(); err == nil {
		wantStdout += fmt.Sprintf("sha256 %s\n", hash)
	}

	t.Run("prints version info", func(t *testing.T) {
		t.Parallel()

		code, stdout, stderr := mock.Run(t, nil, cmd.NewCommand, "", "", "version")
		if code != 0 {
			t.Errorf("Code = %d, wantCode = 0", code)
		}
		mock.AssertOutput(t, "Stdout", stdout, wantStdout)
		mock.AssertOutput(t, "Stderr", stderr, "")
	})

	t.Run("rejects unexpected arguments", func(t *testing.T) {
		t.Parallel()

		code, stdout, _ := mock.Run(t, nil, cmd.NewCommand, "", "", "version", "extra")
		if code != 4 {
			t.Errorf("Code = %d, wantCode = 4", code)
		}
		mock.AssertOutput(t, "Stdout", stdout, "")
	})
}
