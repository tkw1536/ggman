//spellchecker:words foreach
package foreach_test

//spellchecker:words bytes context errors strings testing ggman internal foreach pkglib stream
import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"go.tkw01536.de/ggman/internal/foreach"
	"go.tkw01536.de/pkglib/stream"
)

//spellchecker:words paralleltest uilive

var (
	errRepoFailed  = errors.New("repo operation failed")
	errWriteFailed = errors.New("write failed")
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errWriteFailed
}

func TestRepos_ValidationAndEmpty(t *testing.T) {
	t.Parallel()

	t.Run("negative parallel", func(t *testing.T) {
		t.Parallel()

		ok, failed, err := foreach.Repos(t.Context(), stream.FromNil(), []string{"a"}, -1, "Running", func(context.Context, stream.IOStream, string) error {
			t.Error("run should not be called")
			return nil
		})
		if !errors.Is(err, foreach.ErrParallelNegative) {
			t.Errorf("err = %v, want %v", err, foreach.ErrParallelNegative)
		}
		if ok != 0 || failed != 0 {
			t.Errorf("got (%d, %d), want (0, 0)", ok, failed)
		}
	})

	t.Run("empty repos", func(t *testing.T) {
		t.Parallel()

		ok, failed, err := foreach.Repos(t.Context(), stream.FromNil(), nil, 1, "Running", func(context.Context, stream.IOStream, string) error {
			t.Error("run should not be called")
			return nil
		})
		if err != nil {
			t.Errorf("err = %v, want nil", err)
		}
		if ok != 0 || failed != 0 {
			t.Errorf("got (%d, %d), want (0, 0)", ok, failed)
		}
	})
}

func TestRepos_Sequential(t *testing.T) {
	t.Parallel()

	t.Run("all succeed", func(t *testing.T) {
		t.Parallel()

		var stdout, stderr bytes.Buffer
		io := stream.NewIOStream(&stdout, &stderr, nil)

		ok, failed, err := foreach.Repos(t.Context(), io, []string{"repo1", "repo2"}, 1, "Fetching", func(_ context.Context, _ stream.IOStream, _ string) error {
			return nil
		})
		if err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		if ok != 2 || failed != 0 {
			t.Errorf("got (%d, %d), want (2, 0)", ok, failed)
		}
		wantStdout := "Fetching \"repo1\"\nFetching \"repo2\"\n"
		if stdout.String() != wantStdout {
			t.Errorf("stdout = %q, want %q", stdout.String(), wantStdout)
		}
		if stderr.String() != "" {
			t.Errorf("stderr = %q, want empty", stderr.String())
		}
	})

	t.Run("partial failure continues remaining repos", func(t *testing.T) {
		t.Parallel()

		var stdout, stderr bytes.Buffer
		io := stream.NewIOStream(&stdout, &stderr, nil)

		ok, failed, err := foreach.Repos(t.Context(), io, []string{"ok1", "bad", "ok2"}, 1, "Pulling", func(_ context.Context, _ stream.IOStream, repo string) error {
			if repo == "bad" {
				return errRepoFailed
			}
			return nil
		})
		if err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		if ok != 2 || failed != 1 {
			t.Errorf("got (%d, %d), want (2, 1)", ok, failed)
		}
		if !strings.Contains(stderr.String(), errRepoFailed.Error()) {
			t.Errorf("stderr = %q, want to contain %q", stderr.String(), errRepoFailed.Error())
		}
	})

	t.Run("stdout write error stops immediately", func(t *testing.T) {
		t.Parallel()

		var stderr bytes.Buffer
		io := stream.NewIOStream(failingWriter{}, &stderr, nil)

		_, _, err := foreach.Repos(t.Context(), io, []string{"repo1"}, 1, "Fetching", func(context.Context, stream.IOStream, string) error {
			t.Error("run should not be called after stdout write failure")
			return nil
		})
		if !errors.Is(err, errWriteFailed) {
			t.Errorf("err = %v, want %v", err, errWriteFailed)
		}
	})

	t.Run("stderr write error stops immediately", func(t *testing.T) {
		t.Parallel()

		var stdout bytes.Buffer
		io := stream.NewIOStream(&stdout, failingWriter{}, nil)

		_, _, err := foreach.Repos(t.Context(), io, []string{"bad", "next"}, 1, "Fetching", func(_ context.Context, _ stream.IOStream, repo string) error {
			if repo == "next" {
				t.Error("should not continue after stderr write failure")
			}
			return errRepoFailed
		})
		if !errors.Is(err, errWriteFailed) {
			t.Errorf("err = %v, want %v", err, errWriteFailed)
		}
	})
}

//nolint:paralleltest // uilive.New() is not safe for concurrent invocations across parallel tests under -race
func TestRepos_Parallel(t *testing.T) {
	for _, parallel := range []int{0, 2} {
		var stdout, stderr bytes.Buffer
		io := stream.NewIOStream(&stdout, &stderr, nil)

		ok, failed, err := foreach.Repos(t.Context(), io, []string{"ok1", "bad", "ok2"}, parallel, "Fetching", func(_ context.Context, _ stream.IOStream, repo string) error {
			if repo == "bad" {
				return errRepoFailed
			}
			return nil
		})
		if err != nil {
			t.Fatalf("parallel=%d: err = %v, want nil", parallel, err)
		}
		if ok != 2 || failed != 1 {
			t.Errorf("parallel=%d: got (%d, %d), want (2, 1)", parallel, ok, failed)
		}
		if !strings.Contains(stdout.String(), errRepoFailed.Error()) {
			t.Errorf("parallel=%d: stdout = %q, want to contain %q", parallel, stdout.String(), errRepoFailed.Error())
		}
	}
}
