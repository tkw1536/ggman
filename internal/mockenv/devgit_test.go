//spellchecker:words mockenv
package mockenv_test

//spellchecker:words reflect testing github config ggman internal gggit mockenv testutil pkglib stream testlib
import (
	"reflect"
	"testing"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	gggit "go.tkw01536.de/ggman/internal/git"
	"go.tkw01536.de/ggman/internal/mockenv"
	"go.tkw01536.de/ggman/internal/testutil"
	"go.tkw01536.de/pkglib/stream"
	"go.tkw01536.de/pkglib/testlib"
)

//spellchecker:words gogit tparallel paralleltest

func TestDevGit_Forward(t *testing.T) {
	t.Parallel()

	mp := &mockenv.DevGit{URLMap: make(map[string]string)}
	mp.URLMap["forward-a"] = "backward-a"
	mp.URLMap["forward-b"] = "backward-b"

	tests := []struct {
		name string
		url  string
		want string
	}{
		{"forward-a", "forward-a", "backward-a"},
		{"forward-b", "forward-b", "backward-b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := mp.Forward(tt.url); got != tt.want {
				t.Errorf("DevGit.Forward() = %v, want %v", got, tt.want)
			}
		})
	}

	t.Run("does-not-exist", func(t *testing.T) {
		t.Parallel()

		if panics, _ := testlib.DoesPanic(func() { mp.Forward("does-not-exist") }); !panics {
			t.Errorf("Expected DevGit.Forward() to panic")
		}
	})
}

func TestDevGit_Backward(t *testing.T) {
	t.Parallel()

	mp := &mockenv.DevGit{URLMap: make(map[string]string)}
	mp.URLMap["forward-a"] = "backward-a"
	mp.URLMap["forward-b"] = "backward-b"

	tests := []struct {
		name string
		url  string
		want string
	}{
		{"backward-a", "backward-a", "forward-a"},
		{"backward-b", "backward-b", "forward-b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := mp.Backward(tt.url); got != tt.want {
				t.Errorf("DevGit.Backward() = %v, want %v", got, tt.want)
			}
		})
	}

	t.Run("does-not-exist", func(t *testing.T) {
		t.Parallel()

		if panics, _ := testlib.DoesPanic(func() { mp.Backward("does-not-exist") }); !panics {
			t.Errorf("Expected DevGit.Backward() to panic")
		}
	})
}

func Test_DevGit_GetRemotes(t *testing.T) {
	t.Parallel()

	// This test has been adapted from Test_goGit_GetRemotes.

	mp := &mockenv.DevGit{
		Git:    gggit.NewGoGit(),
		URLMap: make(map[string]string),
	}

	// For this test we have three repositories:
	// 'remote' <- 'cloneA' <- 'cloneB'
	// 'cloneA' has an origin remote pointing to 'remote'.
	// 'cloneB' has an origin remote pointing to 'cloneA'.
	// 'cloneB' also gets an upstream remote pointing to 'remote'.

	// In the mapping we set up:

	// 'git://server.com:2222/cloneA.git' -> cloneA
	// 'git://server.com:2222/remote.git' -> remote

	// GetRemotes() should return the mapped remotes.

	// create an initial remote repository, and add a new bogus commit to it.
	remote, repo := testutil.NewTestRepo(t)
	testutil.CommitTestFiles(repo)

	// clone the remote repository into 'cloneA'.
	// This will create an origin remote pointing to the remote.
	cloneA := testlib.TempDirAbs(t)
	if _, err := git.PlainCloneContext(t.Context(), cloneA, &git.CloneOptions{URL: remote}); err != nil {
		panic(err)
	}

	// clone the 'cloneA' repository into 'cloneB'.
	// This will create an origin remote pointing to 'cloneA'
	cloneB := testlib.TempDirAbs(t)
	repo, err := git.PlainCloneContext(t.Context(), cloneB, &git.CloneOptions{URL: cloneA})
	if err != nil {
		panic(err)
	}

	// create an 'upstream' remote to point to 'remote'.
	if _, err := repo.CreateRemote(&config.RemoteConfig{
		Name: "upstream",
		URLs: []string{remote},
	}); err != nil {
		panic(err)
	}

	mappedCloneA := "git://server.com:2222/cloneA.git"
	mp.URLMap[mappedCloneA] = cloneA

	mappedRemote := "git://server.com:2222/remote.git"
	mp.URLMap[mappedRemote] = remote

	t.Run("GetRemotes() on a repository with a single remote", func(t *testing.T) {
		t.Parallel()

		if !mp.IsRepository(t.Context(), cloneA) {
			panic("IsRepository() failed")
		}

		wantRemotes := map[string]string{
			"origin": mappedRemote,
		}
		remotes, err := mp.GetAllRemotes(t.Context(), cloneA)
		if err != nil {
			t.Error("GetAllRemotes() got err != nil, want err == nil")
		}

		if !reflect.DeepEqual(remotes, wantRemotes) {
			t.Errorf("GetAllRemotes() got remotes = %v, want remotes = %v", remotes, wantRemotes)
		}
	})

	t.Run("GetRemotes() on a repository with more than one remote", func(t *testing.T) {
		t.Parallel()

		if !mp.IsRepository(t.Context(), cloneB) {
			panic("IsRepository() failed")
		}

		wantRemotes := map[string]string{
			"upstream": mappedRemote,
			"origin":   mappedCloneA,
		}
		remotes, err := mp.GetAllRemotes(t.Context(), cloneB)
		if err != nil {
			t.Error("GetAllRemotes() got err != nil, want err == nil")
		}

		if !reflect.DeepEqual(remotes, wantRemotes) {
			t.Errorf("GetAllRemotes() got remotes = %v, want remotes = %v", remotes, wantRemotes)
		}
	})
}

//nolint:tparallel
func Test_DevGit_SetRemoteURLs(t *testing.T) {
	t.Parallel()

	// This test has been adapted from Test_gogit_SetRemoteURLs.

	mp := &mockenv.DevGit{
		Git:    gggit.NewGoGit(),
		URLMap: make(map[string]string),
	}

	// for this test we have two repositories:
	// 'remote' <- 'clone'
	// Clone is a clone of remote.
	// We then try to set the remote url of the origin remote to bogus values.
	// We furthermore map these bogus urls using the URLMap.
	// This should succeed as long as the number of urls stays the same.

	mp.URLMap["https://example.com"] = "https://real.example.com"
	mp.URLMap["https://example2.com"] = "https://real.example2.com"

	// create an initial remote repository, and add a new bogus commit to it.
	remote, repo := testutil.NewTestRepo(t)
	testutil.CommitTestFiles(repo)

	// clone the remote repository into 'clone'
	clone := testlib.TempDirAbs(t)
	repo, err := git.PlainCloneContext(t.Context(), clone, &git.CloneOptions{URL: remote})
	if err != nil {
		panic(err)
	}

	if !mp.IsRepository(t.Context(), clone) {
		panic("IsRepository() failed")
	}

	t.Run("updating existing remote", func(t *testing.T) {
		mp.URLMap["https://origin.example"] = remote
		err := mp.UpdateRemotes(t.Context(), clone, func(url, name string) (string, error) {
			if name != "origin" {
				t.Errorf("UpdateRemotes() got name = %q, want %q", name, "origin")
			}
			if url != "https://origin.example" {
				t.Errorf("UpdateRemotes() got url = %q, want %q", url, "https://origin.example")
			}
			return "https://example.com", nil
		})
		if err != nil {
			t.Errorf("UpdateRemotes() got err = %v, want nil", err)
		}

		cfg, err := repo.Remote("origin")
		if err != nil {
			panic(err)
		}
		gotURLs := cfg.Config().URLs
		wantURLs := []string{"https://real.example.com"}

		if !reflect.DeepEqual(gotURLs, wantURLs) {
			t.Errorf("UpdateRemotes() set urls = %v, want urls = %v", gotURLs, wantURLs)
		}
	})
}

func Test_DevGit_GetCanonicalRemote(t *testing.T) {
	t.Parallel()

	// This test has been adapted from Test_gogit_GetCanonicalRemote.

	mp := &mockenv.DevGit{
		Git:    gggit.NewGoGit(),
		URLMap: make(map[string]string),
	}

	// For this test we have three repositories:
	// 'remote' <- 'cloneA' <- 'cloneB'
	// Each repository has remotes pointing to the previous ones.
	// we also set up a mapping for remote and cloneA.

	// we then ask 'cloneA' and 'cloneB' for their canonical remotes.
	// These should return the mapped versions of 'remote' and 'cloneA' respectively.

	// create an initial remote repository, and add a new bogus commit to it.
	remote, repo := testutil.NewTestRepo(t)
	testutil.CommitTestFiles(repo)

	// clone the remote repository into 'cloneA'.
	// This will create an origin remote pointing to the remote.
	cloneA := testlib.TempDirAbs(t)
	if _, err := git.PlainCloneContext(t.Context(), cloneA, &git.CloneOptions{URL: remote}); err != nil {
		panic(err)
	}

	// clone the 'cloneA' repository into 'cloneB'.
	// This will create an origin remote pointing to 'cloneA'
	cloneB := testlib.TempDirAbs(t)
	repo, err := git.PlainCloneContext(t.Context(), cloneB, &git.CloneOptions{URL: cloneA})
	if err != nil {
		panic(err)
	}

	// create an 'upstream' remote to point to 'remote'.
	if _, err := repo.CreateRemote(&config.RemoteConfig{
		Name: "upstream",
		URLs: []string{remote},
	}); err != nil {
		panic(err)
	}

	mappedCloneA := "git://server.com:2222/cloneA.git"
	mp.URLMap[mappedCloneA] = cloneA

	mappedRemote := "git://server.com:2222/remote.git"
	mp.URLMap[mappedRemote] = remote

	t.Run("GetCanonicalRemote() on a repository with a single remote", func(t *testing.T) {
		t.Parallel()

		if !mp.IsRepository(t.Context(), cloneA) {
			panic("IsRepository() failed")
		}

		url, err := mp.GetRemote(t.Context(), cloneA, "")
		if err != nil {
			t.Error("GetRemote() got err != nil, want err == nil")
		}

		if url != mappedRemote {
			t.Errorf("GetRemote() got url = %v, want url = %v", url, mappedRemote)
		}
	})

	t.Run("GetCanonicalRemote() on a repository with more than a single remote", func(t *testing.T) {
		t.Parallel()

		if !mp.IsRepository(t.Context(), cloneB) {
			panic("IsRepository() failed")
		}

		url, err := mp.GetRemote(t.Context(), cloneB, "")
		if err != nil {
			t.Error("GetRemote() got err != nil, want err == nil")
		}

		if url != mappedCloneA {
			t.Errorf("GetRemote() got url = %v, want url = %v", url, mappedCloneA)
		}
	})
}

func Test_DevGit_Clone(t *testing.T) {
	t.Parallel()

	// This test has been adapted from Test_gogit_Clone.
	mp := &mockenv.DevGit{
		Git:    gggit.NewGoGit(),
		URLMap: make(map[string]string),
	}

	// create an initial remote repository, and add a new bogus commit to it.
	remote, repo := testutil.NewTestRepo(t)
	testutil.CommitTestFiles(repo)

	mappedRemote := "https://example.com/example.git"
	mp.URLMap[mappedRemote] = remote

	t.Run("cloning a repository", func(t *testing.T) {
		t.Parallel()

		clone := testlib.TempDirAbs(t)

		err := mp.Clone(t.Context(), stream.FromNil(), mappedRemote, clone)
		if err != nil {
			t.Error("Clone() got err != nil, want err = nil")
		}

		if _, err := git.PlainOpen(clone); err != nil {
			t.Error("Clone() did not clone repository")
		}
	})
}
