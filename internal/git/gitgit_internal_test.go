package git

//spellchecker:words errors exec path filepath testing ggman internal testutil pkglib stream testlib
import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"go.tkw01536.de/ggman/internal/testutil"
	"go.tkw01536.de/pkglib/stream"
	"go.tkw01536.de/pkglib/testlib"
)

//spellchecker:words gitgit gogit

func newTestGitGit(t *testing.T) *gitgit {
	t.Helper()

	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found in PATH")
	}

	gg := &gitgit{searchPath: os.Getenv("PATH"), exts: []string{".com", ".exe", ".bat", ".cmd"}}
	if err := gg.Init(); err != nil {
		t.Fatalf("gitgit.Init() error = %v", err)
	}
	return gg
}

func Test_gitgit_findGitByExtension(t *testing.T) {
	t.Parallel()

	dirWithExe := testlib.TempDirAbs(t)
	gitExe := filepath.Join(dirWithExe, "git.exe")
	if err := os.WriteFile(gitExe, []byte{}, 0600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	dirWithBoth := testlib.TempDirAbs(t)
	bothCom := filepath.Join(dirWithBoth, "git.com")
	bothExe := filepath.Join(dirWithBoth, "git.exe")
	for _, f := range []string{bothCom, bothExe} {
		if err := os.WriteFile(f, []byte{}, 0600); err != nil {
			t.Fatalf("WriteFile(%q) error = %v", f, err)
		}
	}

	dirWithSubdir := testlib.TempDirAbs(t)
	if err := os.Mkdir(filepath.Join(dirWithSubdir, "git.exe"), 0750); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}

	emptyDir := testlib.TempDirAbs(t)

	tests := []struct {
		name    string
		path    string
		exts    []string
		want    string
		wantErr error
	}{
		{"finds git.exe file", dirWithExe, []string{"exe"}, gitExe, nil},
		{"accepts leading dot and skips empty entries", dirWithExe, []string{"", ".cmd", ".exe"}, gitExe, nil},
		{"respects extension priority (com before exe)", dirWithBoth, []string{".com", ".exe"}, bothCom, nil},
		{"respects extension priority (exe before com)", dirWithBoth, []string{".exe", ".com"}, bothExe, nil},
		{"skips directory named git.exe", dirWithSubdir + string(os.PathListSeparator) + dirWithExe, []string{"exe"}, gitExe, nil},
		{"returns ErrNotFound when missing", emptyDir, []string{"exe", "cmd"}, "", exec.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gg := &gitgit{searchPath: tt.path}
			got, err := gg.findGitByExtension(tt.exts)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got = %q, want %q", got, tt.want)
			}
		})
	}
}

func Test_gitgit_CloneFetchPull(t *testing.T) {
	t.Parallel()

	gg := newTestGitGit(t)

	remotePath, remoteRepo := testutil.NewTestRepo(t)
	clonePath := filepath.Join(testlib.TempDirAbs(t), "clone")

	if err := gg.Clone(t.Context(), stream.FromNil(), remotePath, clonePath); err != nil {
		t.Fatalf("gitgit.Clone() error = %v", err)
	}

	if _, isRepo := gg.IsRepository(t.Context(), clonePath); !isRepo {
		t.Fatalf("cloned path %q is not a git repository", clonePath)
	}

	// Add a new commit to the local remote repository, then fetch and pull.
	testutil.CommitTestFiles(remoteRepo)

	if err := gg.Fetch(t.Context(), stream.FromNil(), clonePath, nil); err != nil {
		t.Fatalf("gitgit.Fetch() error = %v", err)
	}
	if err := gg.Pull(t.Context(), stream.FromNil(), clonePath, nil); err != nil {
		t.Fatalf("gitgit.Pull() error = %v", err)
	}

	// Verify cloning a non-existent local path returns an error.
	badClonePath := filepath.Join(testlib.TempDirAbs(t), "bad-clone")
	if err := gg.Clone(t.Context(), stream.FromNil(), filepath.Join(testlib.TempDirAbs(t), "does-not-exist"), badClonePath); err == nil {
		t.Error("gitgit.Clone() on missing remote returned nil error, want non-nil")
	}
}

func Test_gitgit_IsDirty(t *testing.T) {
	t.Parallel()

	gg := newTestGitGit(t)

	repoPath, repo := testutil.NewTestRepo(t)
	testutil.CommitTestFiles(repo)

	dirty, err := gg.IsDirty(t.Context(), repoPath, nil)
	if err != nil {
		t.Fatalf("gitgit.IsDirty() on clean repo error = %v", err)
	}
	if dirty {
		t.Error("gitgit.IsDirty() on clean repo = true, want false")
	}

	// Modify a tracked file created by NewTestRepo (README.md).
	entries, err := os.ReadDir(repoPath)
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
	var trackedFile string
	for _, entry := range entries {
		if !entry.IsDir() {
			trackedFile = filepath.Join(repoPath, entry.Name())
			break
		}
	}
	if trackedFile == "" {
		t.Fatal("expected at least one tracked file in test repo")
	}
	if err := os.WriteFile(trackedFile, []byte("modified content\n"), 0600); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", trackedFile, err)
	}

	dirty, err = gg.IsDirty(t.Context(), repoPath, nil)
	if err != nil {
		t.Fatalf("gitgit.IsDirty() on dirty repo error = %v", err)
	}
	if !dirty {
		t.Error("gitgit.IsDirty() on dirty repo = false, want true")
	}
}
