package cmd_test

//spellchecker:words testing github plumbing ggman internal mockenv
import (
	"testing"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"go.tkw01536.de/ggman/internal/cmd"
	"go.tkw01536.de/ggman/internal/mockenv"
)

//spellchecker:words GGROOT tparallel paralleltest Storer

//nolint:tparallel,paralleltest
func TestCommandClone(t *testing.T) {
	t.Parallel()

	mock := mockenv.NewMockEnv(t)

	mock.Register("https://gitforge.example/hello/world.git", "git@gitforge.example:hello/world.git")
	mock.Register("https://gitforge.example/hello/world2.git", "git@gitforge.example:hello/world2.git")
	mock.Register("https://gitforge.example/hello/world3.git")
	mock.Register("https://gitforge.example/hello/world4.git", "git@gitforge.example:hello/world4.git")
	mock.Register("https://gitforge.example/hello/world5.git", "git@gitforge.example:hello/world5.git")
	mock.Register("https://gitforge.example/hello/world7.git", "git@gitforge.example:hello/world7.git")
	mock.Register("git@gitforge.example:hello/world8/tree/dev.git")
	mock.Register("https://gitforge.example/hello/world9/tree/dev")
	mock.Register("git@gitforge.example:hello/world10.git")

	// These tests should not be run in parallel, but treated as a single linear test.
	// Each test case depends on the previous one and implicitly relies on the fact that
	// the previous test left the environment in a specific state.
	tests := []struct {
		name    string
		workDir string
		args    []string

		wantCode   uint8
		wantStdout string
		wantStderr string
	}{

		{
			"clone repository that doesn't exist yet",
			"",
			[]string{"clone", "https://gitforge.example/hello/world.git"},

			0,
			"Cloning \"git@gitforge.example:hello/world.git\" into \"${GGROOT gitforge.example hello world}\" ...\n",
			"",
		},

		{
			"clone repository with relative path doesn't exist yet",
			"",
			[]string{"clone", "https://gitforge.example/hello/deep/../world10.git"},

			0,
			"Cloning \"git@gitforge.example:hello/world10.git\" into \"${GGROOT gitforge.example hello world10}\" ...\n",
			"",
		},

		{
			"clone repository into local path",
			mock.Resolve(),
			[]string{"clone", "--plain", "https://gitforge.example/hello/world.git"},

			0,
			"Cloning \"git@gitforge.example:hello/world.git\" into \"${GGROOT world}\" ...\n",
			"",
		},
		{
			"clone repository into specific path",
			mock.Resolve(),
			[]string{"clone", "--to", "somewhere", "https://gitforge.example/hello/world.git"},

			0,
			"Cloning \"git@gitforge.example:hello/world.git\" into \"${GGROOT somewhere}\" ...\n",
			"",
		},
		{
			"clone repository into invalid path path",
			mock.Resolve(),
			[]string{"clone", "--plain", "--to", "somewhere", "https://gitforge.example/hello/world.git"},

			4,
			"",
			"invalid destination: \"--to\" and \"--plain\" may not be used together\n",
		},
		{
			"clone existing repository",
			"",
			[]string{"clone", "https://gitforge.example/hello/world.git"},

			1,
			"Cloning \"git@gitforge.example:hello/world.git\" into \"${GGROOT gitforge.example hello world}\" ...\n",
			"failed to clone repository: another git repository already exists in target location\n",
		},

		{
			"clone existing repository (with force)",
			"",
			[]string{"clone", "--force", "https://gitforge.example/hello/world.git"},

			0,
			"Cloning \"git@gitforge.example:hello/world.git\" into \"${GGROOT gitforge.example hello world}\" ...\nClone already exists in target location, done.\n",
			"",
		},

		{
			"clone relative path",
			"",
			[]string{"clone", "./example"},

			4,
			"",
			"\"./example\": invalid remote URI: invalid scheme, not a remote path\n",
		},

		{
			"clone invalid path",
			"",
			[]string{"clone", "https://gitforge.example/stuff/../../relative.git"},

			4,
			"",
			"\"https://gitforge.example/stuff/../../relative.git\": invalid remote URI: invalid relative path\n",
		},

		{
			"clone relative path (2)",
			"",
			[]string{"clone", "--", "/some/example/path"},

			4,
			"",
			"\"/some/example/path\": invalid remote URI: invalid scheme, not a remote path\n",
		},

		{
			"clone repository with exact url",
			"",
			[]string{"clone", "--exact-url", "https://gitforge.example/hello/world3.git"},

			0,
			"Cloning \"https://gitforge.example/hello/world3.git\" into \"${GGROOT gitforge.example hello world3}\" ...\n",
			"",
		},

		{
			"clone repository and args",
			// this doesn't actually clone (because we don't have a real git)
			// but at least parses the args
			"",
			[]string{"clone", "https://gitforge.example/hello/world4.git", "--", "--depth", "1"},

			1,
			"Cloning \"git@gitforge.example:hello/world4.git\" into \"${GGROOT gitforge.example hello world4}\" ...\n",
			`failed to pass arguments: external "git" not found: --depth 1` + "\n",
		},

		{
			"clone existing repository (with overwrite)",
			"",
			[]string{"clone", "--overwrite", "https://gitforge.example/hello/world.git"},

			0,
			"Deleting existing directory \"${GGROOT gitforge.example hello world}\"\nCloning \"git@gitforge.example:hello/world.git\" into \"${GGROOT gitforge.example hello world}\" ...\n",
			"",
		},

		{
			"clone non-existing repository (with overwrite)",
			"",
			[]string{"clone", "--overwrite", "https://gitforge.example/hello/world5.git"},

			0,
			"Cloning \"git@gitforge.example:hello/world5.git\" into \"${GGROOT gitforge.example hello world5}\" ...\n",
			"",
		},

		{
			"fail to clone existing repository (it's still there)",
			"",
			[]string{"clone", "https://gitforge.example/hello/world.git"},

			1,
			"Cloning \"git@gitforge.example:hello/world.git\" into \"${GGROOT gitforge.example hello world}\" ...\n",
			"failed to clone repository: another git repository already exists in target location\n",
		},

		{
			"clone repository with overwrite and force",
			mock.Resolve(),
			[]string{"clone", "--force", "--overwrite", "https://gitforge.example/hello/world.git"},

			4,
			"",
			"\"--overwrite\" and \"--force\" are incompatible\n",
		},
		{
			name: "clone without args",
			args: []string{"clone"},

			wantCode:   4,
			wantStdout: "",
			wantStderr: "invalid arguments passed: requires at least 1 arg(s), only received 0\n",
		},

		{
			"clone tree url with no-auto-branch",
			"",
			[]string{"clone", "--no-auto-branch", "https://gitforge.example/hello/world7/tree/dev"},

			0,
			"Cloning \"git@gitforge.example:hello/world7.git\" into \"${GGROOT gitforge.example hello world7}\" ...\n",
			"",
		},

		{
			"clone tree url with no-forge-split",
			"",
			[]string{"clone", "--no-forge-split", "https://gitforge.example/hello/world8/tree/dev"},

			0,
			"Cloning \"git@gitforge.example:hello/world8/tree/dev.git\" into \"${GGROOT gitforge.example hello world8 tree dev}\" ...\n",
			"",
		},

		{
			"clone tree url with exact-url",
			"",
			[]string{"clone", "--exact-url", "https://gitforge.example/hello/world9/tree/dev"},

			0,
			"Cloning \"https://gitforge.example/hello/world9/tree/dev\" into \"${GGROOT gitforge.example hello world9 tree dev}\" ...\n",
			"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := mock.Run(t, nil, cmd.NewCommand, tt.workDir, "", tt.args...)
			if code != tt.wantCode {
				t.Errorf("Code = %d, wantCode = %d", code, tt.wantCode)
			}
			mock.AssertOutput(t, "Stdout", stdout, tt.wantStdout)
			mock.AssertOutput(t, "Stderr", stderr, tt.wantStderr)
		})
	}
}

func TestCommandClone_ForgeTreeAutoBranch(t *testing.T) {
	t.Parallel()

	mock := mockenv.NewMockEnv(t)

	repo, _ := mock.Register("https://gitforge.example/hello/world-tree.git", "git@gitforge.example:hello/world-tree.git")
	head, err := repo.Head()
	if err != nil {
		t.Fatalf("Head() error = %v", err)
	}
	if err := repo.Storer.SetReference(plumbing.NewHashReference(
		plumbing.NewBranchReferenceName("dev"),
		head.Hash(),
	)); err != nil {
		t.Fatalf("SetReference() error = %v", err)
	}

	code, stdout, stderr := mock.Run(t, nil, cmd.NewCommand, "", "", "clone", "https://gitforge.example/hello/world-tree/tree/dev")
	if code != 0 {
		t.Errorf("Code = %d, wantCode = 0", code)
	}
	mock.AssertOutput(t, "Stdout", stdout, "Cloning branch \"dev\" of \"git@gitforge.example:hello/world-tree.git\" into \"${GGROOT gitforge.example hello world-tree}\" ...\n")
	mock.AssertOutput(t, "Stderr", stderr, "")

	cloned, err := git.PlainOpen(mock.Resolve("gitforge.example", "hello", "world-tree"))
	if err != nil {
		t.Fatalf("PlainOpen() error = %v", err)
	}
	clonedHead, err := cloned.Head()
	if err != nil {
		t.Fatalf("Head() error = %v", err)
	}
	if got := clonedHead.Name().Short(); got != "dev" {
		t.Errorf("HEAD = %q, want %q", got, "dev")
	}
}

//nolint:tparallel,paralleltest
func TestCommandRequire(t *testing.T) {
	t.Parallel()

	mock := mockenv.NewMockEnv(t)
	mock.Register("https://gitforge.example/hello/world.git", "git@gitforge.example:hello/world.git")

	tests := []struct {
		name       string
		args       []string
		wantCode   uint8
		wantStdout string
		wantStderr string
	}{
		{
			"require repository that doesn't exist yet",
			[]string{"require", "https://gitforge.example/hello/world.git"},
			0,
			"Cloning \"git@gitforge.example:hello/world.git\" into \"${GGROOT gitforge.example hello world}\" ...\n",
			"",
		},
		{
			"require repository that already exists",
			[]string{"require", "https://gitforge.example/hello/world.git"},
			0,
			"Cloning \"git@gitforge.example:hello/world.git\" into \"${GGROOT gitforge.example hello world}\" ...\nClone already exists in target location, done.\n",
			"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := mock.Run(t, nil, cmd.NewCommand, "", "", tt.args...)
			if code != tt.wantCode {
				t.Errorf("Code = %d, wantCode = %d", code, tt.wantCode)
			}
			mock.AssertOutput(t, "Stdout", stdout, tt.wantStdout)
			mock.AssertOutput(t, "Stderr", stderr, tt.wantStderr)
		})
	}
}
