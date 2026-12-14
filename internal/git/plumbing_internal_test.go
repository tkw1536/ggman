package git

//spellchecker:words errors path filepath reflect slices testing github config plumbing format formatcfg ggman internal testutil pkglib stream testlib
import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	"github.com/go-git/go-git/v6/plumbing"
	formatcfg "github.com/go-git/go-git/v6/plumbing/format/config"
	"go.tkw01536.de/ggman/internal/testutil"
	"go.tkw01536.de/pkglib/stream"
	"go.tkw01536.de/pkglib/testlib"
)

//spellchecker:words gogit commita commitb worktree tparallel paralleltest Storer formatcfg

func Test_gogit_IsRepository(t *testing.T) {
	t.Parallel()

	var gg gogit

	// for this test, we make three directories for testing:
	// - a folder with an existing repository in it
	// - an empty folder
	// - a deleted folder
	// Only in the first of these IsRepository() should return true on.

	// make a folder with an empty repository
	existingRepo, _ := testutil.NewTestRepo(t)

	// make an empty folder
	emptyFolder := testlib.TempDirAbs(t)

	// create a new folder that is deleted
	deletedFolder := filepath.Join(testlib.TempDirAbs(t), "noExist")

	type args struct {
		localPath string
	}
	tests := []struct {
		name       string
		args       args
		wantIsRepo bool
	}{
		{"existing repository is a repository", args{existingRepo}, true},
		{"empty folder is not repository", args{emptyFolder}, false},
		{"deleted folder is not repository", args{deletedFolder}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, gotIsRepo := gg.IsRepository(t.Context(), tt.args.localPath)
			if gotIsRepo != tt.wantIsRepo {
				t.Errorf("gogit.IsRepository() gotIsRepo = %v, want %v", gotIsRepo, tt.wantIsRepo)
			}
		})
	}
}

func Test_gogit_IsRepositoryUnsafe(t *testing.T) {
	t.Parallel()

	var gg gogit

	// This test behaves like the IsRepository() test.
	// We again make three directories for testing:
	// - a folder with an existing repository in it
	// - an empty folder
	// - a deleted folder
	// Only in the first of these IsRepositoryUnsafe() should return true on.

	// make a folder with an empty repository
	existingRepo, _ := testutil.NewTestRepo(t)

	// make an empty folder
	emptyFolder := testlib.TempDirAbs(t)

	// create a new folder that is deleted
	deletedFolder := filepath.Join(testlib.TempDirAbs(t), "noExist")

	type args struct {
		localPath string
	}
	tests := []struct {
		name       string
		args       args
		wantIsRepo bool
	}{
		{"existing repository is a repository", args{existingRepo}, true},
		{"empty folder is not repository", args{emptyFolder}, false},
		{"deleted folder is not repository", args{deletedFolder}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotIsRepo := gg.IsRepositoryUnsafe(t.Context(), tt.args.localPath)
			if gotIsRepo != tt.wantIsRepo {
				t.Errorf("gogit.IsRepositoryUnsafe() gotIsRepo = %v, want %v", gotIsRepo, tt.wantIsRepo)
			}
		})
	}
}

func Test_gogit_GetHeadRef(t *testing.T) {
	t.Parallel()

	var gg gogit

	// for this test we make three repositories:
	// - one with an empty repository
	// - one with a checked out branch 'test'
	// - one with a checked out hash

	// make an empty repository
	emptyRepo, _ := testutil.NewTestRepo(t)

	// make a new repository and checkout a new branch 'test'
	branchTestCheckout, repo := testutil.NewTestRepo(t)
	worktree, commit := testutil.CommitTestFiles(repo)
	if err := worktree.Checkout(&git.CheckoutOptions{
		Hash:   commit,
		Branch: plumbing.NewBranchReferenceName("test"),
		Create: true,
	}); err != nil {
		panic(err)
	}

	// make a new repository and checkout a hash
	hashCheckout, repo := testutil.NewTestRepo(t)
	worktree, commit = testutil.CommitTestFiles(repo)
	if err := worktree.Checkout(&git.CheckoutOptions{
		Hash: commit,
	}); err != nil {
		panic(err)
	}

	type args struct {
		clonePath string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{"head of empty repository is not defined", args{emptyRepo}, "", true},
		{"head of a branch is the branch", args{branchTestCheckout}, "test", false},
		{"head of commit without branch or tag is a hash", args{hashCheckout}, commit.String(), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// get the repo object
			ggRepoObject, isRepo := gg.IsRepository(t.Context(), tt.args.clonePath)
			if !isRepo {
				panic("IsRepository() failed")
			}

			got, err := gg.GetHeadRef(t.Context(), tt.args.clonePath, ggRepoObject)
			if (err != nil) != tt.wantErr {
				t.Errorf("gogit.GetHeadRef() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("gogit.GetHeadRef() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_gogit_GetRemotes(t *testing.T) {
	t.Parallel()

	var gg gogit

	// For this test we have three repositories:
	// 'remote' <- 'cloneA' <- 'cloneB'
	// 'cloneA' has an origin remote pointing to 'remote'.
	// 'cloneB' has an origin remote pointing to 'cloneA'.
	// 'cloneB' also gets an upstream remote pointing to 'remote'.
	// GetRemotes() should return all of them.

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

	t.Run("GetRemotes() on a repository with a single remote", func(t *testing.T) {
		t.Parallel()

		ggRepoObject, isRepo := gg.IsRepository(t.Context(), cloneA)
		if !isRepo {
			panic("IsRepository() failed")
		}

		wantRemotes := map[string][]string{
			"origin": {remote},
		}
		remotes, err := gg.GetRemotes(t.Context(), cloneA, ggRepoObject)
		if err != nil {
			t.Error("GetRemotes() got err != nil, want err == nil")
		}

		if !reflect.DeepEqual(remotes, wantRemotes) {
			t.Errorf("GetRemotes() got remotes = %v, want remotes = %v", remotes, wantRemotes)
		}
	})

	t.Run("GetRemotes() on a repository with more than one remote", func(t *testing.T) {
		t.Parallel()

		ggRepoObject, isRepo := gg.IsRepository(t.Context(), cloneB)
		if !isRepo {
			panic("IsRepository() failed")
		}

		wantRemotes := map[string][]string{
			"upstream": {remote},
			"origin":   {cloneA},
		}
		remotes, err := gg.GetRemotes(t.Context(), cloneB, ggRepoObject)
		if err != nil {
			t.Error("GetRemotes() got err != nil, want err == nil")
		}

		if !reflect.DeepEqual(remotes, wantRemotes) {
			t.Errorf("GetRemotes() got remotes = %v, want remotes = %v", remotes, wantRemotes)
		}
	})
}

func Test_gogit_GetCanonicalRemote(t *testing.T) {
	t.Parallel()

	var gg gogit

	// For this test we have three repositories:
	// 'remote' <- 'cloneA' <- 'cloneB'
	// Each repository has remotes pointing to the previous ones.
	// we then ask 'cloneA' and 'cloneB' for their canonical remotes.
	// These should return 'remote' and 'cloneA' respectively.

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

	t.Run("GetCanonicalRemote() on a repository with a single remote", func(t *testing.T) {
		t.Parallel()

		ggRepoObject, isRepo := gg.IsRepository(t.Context(), cloneA)
		if !isRepo {
			panic("IsRepository() failed")
		}

		wantName := "origin"
		wantURLs := []string{remote}

		name, urls, err := gg.GetCanonicalRemote(t.Context(), cloneA, ggRepoObject)
		if err != nil {
			t.Error("GetCanonicalRemote() got err != nil, want err == nil")
		}

		if name != wantName {
			t.Errorf("GetCanonicalRemote() got name = %v, want name = %v", name, wantName)
		}
		if !reflect.DeepEqual(urls, wantURLs) {
			t.Errorf("GetCanonicalRemote() got urls = %v, want urls = %v", urls, wantURLs)
		}
	})

	t.Run("GetCanonicalRemote() on a repository with more than a single remote", func(t *testing.T) {
		t.Parallel()

		ggRepoObject, isRepo := gg.IsRepository(t.Context(), cloneB)
		if !isRepo {
			panic("IsRepository() failed")
		}

		wantName := "origin"
		wantURLs := []string{cloneA}

		name, urls, err := gg.GetCanonicalRemote(t.Context(), cloneB, ggRepoObject)
		if err != nil {
			t.Error("GetCanonicalRemote() got err != nil, want err == nil")
		}

		if name != wantName {
			t.Errorf("GetCanonicalRemote() got name = %v, want name = %v", name, wantName)
		}
		if !reflect.DeepEqual(urls, wantURLs) {
			t.Errorf("GetCanonicalRemote() got urls = %v, want urls = %v", urls, wantURLs)
		}
	})
}

func Test_gogit_DeleteRemote(t *testing.T) {
	t.Parallel()

	var gg gogit

	// create an initial remote repository, and add a new bogus commit to it.
	remote, repo := testutil.NewTestRepo(t)
	testutil.CommitTestFiles(repo)

	// clone the remote repository into 'clone'.
	// This will create an origin remote pointing to the remote.
	clone := testlib.TempDirAbs(t)
	repo, err := git.PlainCloneContext(t.Context(), clone, &git.CloneOptions{URL: remote})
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

	// get a repo object
	ggRepoObject, isRepo := gg.IsRepository(t.Context(), clone)
	if !isRepo {
		panic("IsRepository() failed")
	}

	// delete the remote
	if err := gg.DeleteRemote(t.Context(), clone, ggRepoObject, "upstream"); err != nil {
		t.Error("DeleteRemote() got err != nil, want err = nil")
	}

	// check that it's gone
	remoteAfter, err := gg.GetRemotes(t.Context(), clone, ggRepoObject)
	if err != nil {
		t.Error("GetRemotes() got err != nil, want err = nil")
	}
	if _, ok := remoteAfter["origin"]; !ok {
		t.Error("DeleteRemote() deleted origin remote")
	}
	if _, ok := remoteAfter["upstream"]; ok {
		t.Error("DeleteRemote() did not delete remote")
	}
}

func Test_gogit_GetUsedRemotes(t *testing.T) {
	t.Parallel()

	t.Run("Repository with unused remote", func(t *testing.T) {
		t.Parallel()

		var gg gogit

		// create an initial remote repository, and add a new bogus commit to it.
		remote, repo := testutil.NewTestRepo(t)
		testutil.CommitTestFiles(repo)

		// clone the remote repository into 'clone'.
		// This will create an origin remote pointing to the remote.
		clone := testlib.TempDirAbs(t)
		repo, err := git.PlainCloneContext(t.Context(), clone, &git.CloneOptions{URL: remote})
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

		// get a repo object
		ggRepoObject, isRepo := gg.IsRepository(t.Context(), clone)
		if !isRepo {
			panic("IsRepository() failed")
		}

		// get the used remotes
		usedRemotes, err := gg.GetUsedRemotes(t.Context(), clone, ggRepoObject)
		if err != nil {
			t.Error("GetUsedRemotes() got err != nil, want err = nil")
		}
		if !reflect.DeepEqual(usedRemotes, []string{"origin"}) {
			t.Errorf("GetUsedRemotes() got used remotes = %v, want used remotes = %v", usedRemotes, []string{"origin"})
		}
	})

	t.Run("Repository without unused remotes", func(t *testing.T) {
		t.Parallel()

		var gg gogit

		// create an initial remote repository, and add a new bogus commit to it.
		remote, repo := testutil.NewTestRepo(t)
		testutil.CommitTestFiles(repo)

		// clone the remote repository into 'clone'.
		// This will create an origin remote pointing to the remote.
		clone := testlib.TempDirAbs(t)
		repo, err := git.PlainCloneContext(t.Context(), clone, &git.CloneOptions{URL: remote})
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

		testutil.CreateTrackingBranch(repo, "upstream", "feature", "feature")

		// get a repo object
		ggRepoObject, isRepo := gg.IsRepository(t.Context(), clone)
		if !isRepo {
			panic("IsRepository() failed")
		}

		// get the used remotes
		usedRemotes, err := gg.GetUsedRemotes(t.Context(), clone, ggRepoObject)
		if err != nil {
			t.Error("GetUsedRemotes() got err != nil, want err = nil")
		}
		if !reflect.DeepEqual(usedRemotes, []string{"origin", "upstream"}) {
			t.Errorf("GetUsedRemotes() got used remotes = %v, want used remotes = %v", usedRemotes, []string{"origin", "upstream"})
		}
	})
}

//nolint:tparallel,paralleltest
func Test_gogit_SetRemoteURLs(t *testing.T) {
	t.Parallel()

	var gg gogit

	// for this test we have two repositories:
	// 'remote' <- 'clone'
	// Clone is a clone of remote.
	// We then try to set the remote url of the origin remote to bogus values.
	// This should succeed as long as the number of urls stays the same.

	// create an initial remote repository, and add a new bogus commit to it.
	remote, repo := testutil.NewTestRepo(t)
	testutil.CommitTestFiles(repo)

	// clone the remote repository into 'clone'
	clone := testlib.TempDirAbs(t)
	repo, err := git.PlainCloneContext(t.Context(), clone, &git.CloneOptions{URL: remote})
	if err != nil {
		panic(err)
	}

	// get a repo object
	ggRepoObject, isRepo := gg.IsRepository(t.Context(), clone)
	if !isRepo {
		panic("IsRepository() failed")
	}

	t.Run("setting existing remote with correct length", func(t *testing.T) {
		urls := []string{"https://example.com"}

		err := gg.SetRemoteURLs(t.Context(), clone, ggRepoObject, "origin", urls)
		if err != nil {
			t.Error("SetRemoteURLs() got err != nil, want err = nil")
		}

		cfg, err := repo.Remote("origin")
		if err != nil {
			panic(err)
		}
		gotURLs := cfg.Config().URLs

		if !reflect.DeepEqual(gotURLs, urls) {
			t.Errorf("SetRemoteURLs() set urls = %v, want urls = %v", gotURLs, urls)
		}
	})

	t.Run("setting existing remote with incorrect length", func(t *testing.T) {
		urls := []string{"https://example.com", "https://example2.com"}

		err := gg.SetRemoteURLs(t.Context(), clone, ggRepoObject, "origin", urls)
		if err == nil {
			t.Error("SetRemoteURLs() got err = nil, want err != nil")
		}

		cfg, err := repo.Remote("origin")
		if err != nil {
			panic(err)
		}
		gotURLs := cfg.Config().URLs

		if reflect.DeepEqual(gotURLs, urls) {
			t.Errorf("SetRemoteURLs() set urls = %v, did not want urls = %v", gotURLs, urls)
		}
	})

	t.Run("setting non-existent remote", func(t *testing.T) {
		urls := []string{"https://example.com", "https://example2.com"}

		err := gg.SetRemoteURLs(t.Context(), clone, ggRepoObject, "upstream", urls)
		if err == nil {
			t.Error("SetRemoteURLs() got err = nil, want err != nil")
		}
	})
}

func Test_gogit_Clone(t *testing.T) {
	t.Parallel()

	var gg gogit

	// create an initial remote repository, and add a new bogus commit to it.
	remote, repo := testutil.NewTestRepo(t)
	_, commit := testutil.CommitTestFiles(repo)

	// also create a 'dev' branch on the remote
	if err := repo.Storer.SetReference(plumbing.NewHashReference(
		plumbing.NewBranchReferenceName("dev"),
		commit,
	)); err != nil {
		panic(err)
	}

	t.Run("cloning a repository", func(t *testing.T) {
		t.Parallel()

		clone := testlib.TempDirAbs(t)

		err := gg.Clone(t.Context(), stream.FromNil(), remote, clone)
		if err != nil {
			t.Error("Clone() got err != nil, want err = nil")
		}

		cloned, err := git.PlainOpen(clone)
		if err != nil {
			t.Error("Clone() did not clone repository")
			return
		}
		head, err := cloned.Head()
		if err != nil {
			t.Errorf("Clone() Head() error = %v", err)
			return
		}
		if got := head.Name().Short(); got != "master" {
			t.Errorf("Clone() HEAD = %q, want %q", got, "master")
		}
	})

	t.Run("cloning a repository with --branch", func(t *testing.T) {
		t.Parallel()

		clone := testlib.TempDirAbs(t)

		err := gg.Clone(t.Context(), stream.FromNil(), remote, clone, "--branch", "dev")
		if err != nil {
			t.Errorf("Clone() got err = %v, want err = nil", err)
			return
		}

		cloned, err := git.PlainOpen(clone)
		if err != nil {
			t.Error("Clone() did not clone repository")
			return
		}
		head, err := cloned.Head()
		if err != nil {
			t.Errorf("Clone() Head() error = %v", err)
			return
		}
		if got := head.Name().Short(); got != "dev" {
			t.Errorf("Clone() HEAD = %q, want %q", got, "dev")
		}
	})

	t.Run("cloning a repository with unsupported arguments", func(t *testing.T) {
		t.Parallel()

		clone := testlib.TempDirAbs(t)

		err := gg.Clone(t.Context(), stream.FromNil(), remote, clone, "--depth", "1")
		if !errors.Is(err, ErrArgumentsUnsupported) {
			t.Error("Clone() got err != ErrArgumentsUnsupported, want err = ErrArgumentsUnsupported")
		}
	})
}

//nolint:tparallel,paralleltest
func Test_gogit_Fetch(t *testing.T) {
	t.Parallel()

	var gg gogit

	// In this test we have three repositories:
	// 'upstream' with commits 'commitA' and 'commitB2'
	// 'origin' with commits 'commitA' and 'commitB1'
	// 'clone' with commits 'commitA'
	//
	// 'clone' has two remotes, upstream and origin which point to the respective repositories.
	// After fetching, the clone should become aware of both commits.

	// create an initial upstream repository, and add a new bogus commit to it.
	upstream, upstreamRepo := testutil.NewTestRepo(t)
	_, commitA := testutil.CommitTestFiles(upstreamRepo)

	// clone upstream@commitA to the remote
	remote := testlib.TempDirAbs(t)
	remoteRepo, err := git.PlainCloneContext(t.Context(), remote, &git.CloneOptions{URL: upstream})
	if err != nil {
		panic(err)
	}

	// clone remote to the local clone
	clone := testlib.TempDirAbs(t)
	cloneRepo, err := git.PlainCloneContext(t.Context(), clone, &git.CloneOptions{URL: remote})
	if err != nil {
		panic(err)
	}

	// create an 'upstream' remote to point to 'remote'.
	if _, err := cloneRepo.CreateRemote(&config.RemoteConfig{
		Name: "upstream",
		URLs: []string{upstream},
	}); err != nil {
		panic(err)
	}

	// make distinct commits to the upstream and remote repo
	_, commitB1 := testutil.CommitTestFiles(upstreamRepo)
	_, commitB2 := testutil.CommitTestFiles(remoteRepo)

	// get a repo object
	ggRepoObject, isRepo := gg.IsRepository(t.Context(), clone)
	if !isRepo {
		panic("IsRepository() failed")
	}

	t.Run("fetching fetches all remotes", func(t *testing.T) {
		err := gg.Fetch(t.Context(), stream.FromNil(), clone, ggRepoObject)
		if err != nil {
			t.Error("Fetch() returned err != nil, want err = nil")
		}

		head, err := cloneRepo.Head()
		if err != nil {
			panic(err)
		}

		if head.Hash() != commitA {
			t.Error("Fetch() updated HEAD")
		}

		gotOrigin, err := cloneRepo.Reference("refs/remotes/origin/master", true)
		if err != nil {
			panic(err)
		}
		if gotOrigin.Hash() != commitB2 {
			t.Error("Fetch() did not fetch origin properly")
		}

		gotUpstream, err := cloneRepo.Reference("refs/remotes/upstream/master", true)
		if err != nil {
			panic(err)
		}
		if gotUpstream.Hash() != commitB1 {
			t.Error("Fetch() did not fetch upstream properly")
		}
	})

	t.Run("fetching an up-to-date repo returns no error", func(t *testing.T) {
		err := gg.Fetch(t.Context(), stream.FromNil(), clone, ggRepoObject)
		if err != nil {
			t.Error("Fetch() returned err != nil, want err = nil")
		}
	})
}

//nolint:tparallel,paralleltest
func Test_gogit_Pull(t *testing.T) {
	t.Parallel()

	var gg gogit

	// In this test we have two repositories:
	// 'origin' with commits 'commitA' and 'commitB'
	// 'clone' with commit 'commitA'
	// after pulling clone should have updated to commitB.

	// create the upstream repository
	origin, originRepo := testutil.NewTestRepo(t)
	testutil.CommitTestFiles(originRepo)

	// clone remote to the local clone
	clone := testlib.TempDirAbs(t)
	cloneRepo, err := git.PlainCloneContext(t.Context(), clone, &git.CloneOptions{URL: origin})
	if err != nil {
		panic(err)
	}

	// create a second commit in the remote repo
	_, commitB := testutil.CommitTestFiles(originRepo)

	// get a repo object
	ggRepoObject, isRepo := gg.IsRepository(t.Context(), clone)
	if !isRepo {
		panic("IsRepository() failed")
	}

	t.Run("pulling pulls a repository", func(t *testing.T) {
		err := gg.Pull(t.Context(), stream.FromNil(), clone, ggRepoObject)
		if err != nil {
			t.Error("Pull() returned err != nil, want err = nil")
		}

		head, err := cloneRepo.Head()
		if err != nil {
			panic(err)
		}

		if head.Hash() != commitB {
			t.Error("Pull() did not update HEAD")
		}
	})

	t.Run("pulling an up-to-date repo returns no error", func(t *testing.T) {
		err := gg.Pull(t.Context(), stream.FromNil(), clone, ggRepoObject)
		if err != nil {
			t.Error("Pull() returned err != nil, want err = nil")
		}
	})
}

func Test_gogit_GetBranches(t *testing.T) {
	t.Parallel()

	var gg gogit

	// In this test we only have a single repository.
	// We create two branches 'branchA' and 'branchB'
	clone, repo := testutil.NewTestRepo(t)

	wt, _ := testutil.CommitTestFiles(repo)

	if err := wt.Checkout(&git.CheckoutOptions{
		Branch: plumbing.NewBranchReferenceName("branchA"),
		Create: true,
	}); err != nil {
		panic(err)
	}

	if err := wt.Checkout(&git.CheckoutOptions{
		Branch: plumbing.NewBranchReferenceName("branchB"),
		Create: true,
	}); err != nil {
		panic(err)
	}

	type args struct {
		clonePath string
	}
	tests := []struct {
		name         string
		args         args
		wantBranches []string
		wantErr      bool
	}{
		{"list all branches", args{clone}, []string{"branchA", "branchB", "master"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ggRepoObject, isRepo := gg.IsRepository(t.Context(), tt.args.clonePath)
			if !isRepo {
				panic("IsRepository() failed")
			}

			gotBranches, err := gg.GetBranches(t.Context(), tt.args.clonePath, ggRepoObject)
			if (err != nil) != tt.wantErr {
				t.Errorf("gogit.GetBranches() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			// sort for test cases
			slices.Sort(gotBranches)
			slices.Sort(tt.wantBranches)

			if !reflect.DeepEqual(gotBranches, tt.wantBranches) {
				t.Errorf("gogit.GetBranches() = %v, want %v", gotBranches, tt.wantBranches)
			}
		})
	}
}

func Test_gogit_ContainsBranch(t *testing.T) {
	t.Parallel()

	var gg gogit

	// In this test we only have a single repository.
	// We create two branches 'branchA' and 'branchB'
	clone, repo := testutil.NewTestRepo(t)
	if err := repo.CreateBranch(&config.Branch{Name: "branchA"}); err != nil {
		panic(err)
	}
	if err := repo.CreateBranch(&config.Branch{Name: "branchB"}); err != nil {
		panic(err)
	}

	type args struct {
		branch string
	}
	tests := []struct {
		name         string
		args         args
		wantContains bool
		wantErr      bool
	}{
		{"branchA exists", args{"branchA"}, true, false},
		{"branchB exists", args{"branchB"}, true, false},
		{"branchC does not exist", args{"branchC"}, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ggRepoObject, isRepo := gg.IsRepository(t.Context(), clone)
			if !isRepo {
				panic("IsRepository() failed")
			}

			gotContains, err := gg.ContainsBranch(t.Context(), clone, ggRepoObject, tt.args.branch)
			if (err != nil) != tt.wantErr {
				t.Errorf("gogit.ContainsBranch() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotContains != tt.wantContains {
				t.Errorf("gogit.ContainsBranch() = %v, want %v", gotContains, tt.wantContains)
			}
		})
	}
}

func Test_gogit_IsDirty(t *testing.T) {
	t.Parallel()

	var gg gogit

	// In this test we have a dirty and a clean repository
	cleanClone, _ := testutil.NewTestRepo(t)

	dirtyClone, _ := testutil.NewTestRepo(t)
	if err := os.WriteFile(path.Join(dirtyClone, "example"), []byte{}, 0600); err != nil {
		panic(err)
	}

	type args struct {
		clonePath string
	}
	tests := []struct {
		name      string
		args      args
		wantDirty bool
		wantErr   bool
	}{
		{"clean repo is not dirty", args{clonePath: cleanClone}, false, false},
		{"dirty repo is dirty", args{clonePath: dirtyClone}, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ggRepoObject, isRepo := gg.IsRepository(t.Context(), tt.args.clonePath)
			if !isRepo {
				panic("IsRepository() failed")
			}

			gotDirty, err := gg.IsDirty(t.Context(), tt.args.clonePath, ggRepoObject)
			if (err != nil) != tt.wantErr {
				t.Errorf("gogit.IsDirty() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotDirty != tt.wantDirty {
				t.Errorf("gogit.IsDirty() = %v, want %v", gotDirty, tt.wantDirty)
			}
		})
	}
}

func Test_gogit_IsSync(t *testing.T) {
	t.Parallel()

	var gg gogit

	// an upstream repository (has upstream itself)
	upstream, upstreamRepo := testutil.NewTestRepo(t)
	_, h1 := testutil.CommitTestFiles(upstreamRepo)
	testutil.CommitTestFiles(upstreamRepo)

	// a downstream clone that is one commit behind!
	downstreamBehind := testlib.TempDirAbs(t)
	behindRepo, err := git.PlainCloneContext(t.Context(), downstreamBehind, &git.CloneOptions{
		URL: upstream,
	})
	if err != nil {
		panic(err)
	}
	wt, err := behindRepo.Worktree()
	if err != nil {
		panic(err)
	}
	if err := wt.Reset(&git.ResetOptions{
		Mode:   git.HardReset,
		Commit: h1,
	}); err != nil {
		panic(err)
	}

	// a downstream repository that is in sync
	downstreamOK := testlib.TempDirAbs(t)
	if _, err := git.PlainCloneContext(t.Context(), downstreamOK, &git.CloneOptions{URL: upstream}); err != nil {
		panic(err)
	}

	// a downstream clone that is behind
	downstreamAhead := testlib.TempDirAbs(t)
	aheadRepo, err := git.PlainCloneContext(t.Context(), downstreamAhead, &git.CloneOptions{URL: upstream})
	if err != nil {
		panic(err)
	}
	testutil.CommitTestFiles(aheadRepo)

	type args struct {
		clonePath string
	}
	tests := []struct {
		name     string
		args     args
		wantSync bool
		wantErr  bool
	}{
		{"upstream repo is synced", args{clonePath: upstream}, true, false},
		{"cloned repo that is behind is not synced", args{clonePath: downstreamBehind}, false, false},
		{"cloned repo that is ahead is not synced", args{clonePath: downstreamAhead}, false, false},
		{"cloned repo that is in sync is synced", args{clonePath: downstreamOK}, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ggRepoObject, isRepo := gg.IsRepository(t.Context(), tt.args.clonePath)
			if !isRepo {
				panic("IsRepository() failed")
			}

			gotSync, err := gg.IsSync(t.Context(), tt.args.clonePath, ggRepoObject)
			if (err != nil) != tt.wantErr {
				t.Errorf("gogit.IsSync() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotSync != tt.wantSync {
				t.Errorf("gogit.IsSync() = %v, want %v", gotSync, tt.wantSync)
			}
		})
	}
}

func Test_gogit_SHA256(t *testing.T) {
	t.Parallel()

	var gg gogit

	// initialize an upstream SHA-256 repository and create an initial commit
	upstream := testlib.TempDirAbs(t)
	upstreamRepo, err := git.PlainInit(upstream, false, git.WithObjectFormat(formatcfg.SHA256))
	if err != nil {
		t.Fatalf("git.PlainInit(SHA256) error = %v", err)
	}
	_, commitA := testutil.CommitTestFiles(upstreamRepo)
	if len(commitA.String()) != formatcfg.SHA256.HexSize() {
		t.Fatalf("commitA hash length = %d, want %d", len(commitA.String()), formatcfg.SHA256.HexSize())
	}

	// clone the SHA-256 repository using gogit.Clone
	clone := testlib.TempDirAbs(t)
	if err := gg.Clone(t.Context(), stream.FromNil(), upstream, clone); err != nil {
		t.Fatalf("gogit.Clone() error = %v", err)
	}

	repoObj, isRepo := gg.IsRepository(t.Context(), clone)
	if !isRepo {
		t.Fatalf("gogit.IsRepository(%q) = false, want true", clone)
	}

	// check remotes, branches, head ref, dirty, and sync status
	remotes, err := gg.GetRemotes(t.Context(), clone, repoObj)
	if err != nil {
		t.Fatalf("gogit.GetRemotes() error = %v", err)
	}
	if !reflect.DeepEqual(remotes, map[string][]string{"origin": {upstream}}) {
		t.Errorf("gogit.GetRemotes() = %v, want map[origin:[%s]]", remotes, upstream)
	}

	headRef, err := gg.GetHeadRef(t.Context(), clone, repoObj)
	if err != nil {
		t.Fatalf("gogit.GetHeadRef() error = %v", err)
	}
	if headRef == "" {
		t.Errorf("gogit.GetHeadRef() = empty, want branch name")
	}

	branches, err := gg.GetBranches(t.Context(), clone, repoObj)
	if err != nil {
		t.Fatalf("gogit.GetBranches() error = %v", err)
	}
	if !slices.Contains(branches, headRef) {
		t.Errorf("gogit.GetBranches() = %v, want to contain %q", branches, headRef)
	}

	dirty, err := gg.IsDirty(t.Context(), clone, repoObj)
	if err != nil || dirty {
		t.Errorf("gogit.IsDirty() = (%v, %v), want (false, nil)", dirty, err)
	}

	synced, err := gg.IsSync(t.Context(), clone, repoObj)
	if err != nil || !synced {
		t.Errorf("gogit.IsSync() = (%v, %v), want (true, nil)", synced, err)
	}

	// commit upstream, fetch (now behind), then pull (back in sync)
	_, commitB := testutil.CommitTestFiles(upstreamRepo)
	if err := gg.Fetch(t.Context(), stream.FromNil(), clone, repoObj); err != nil {
		t.Fatalf("gogit.Fetch() error = %v", err)
	}

	synced, err = gg.IsSync(t.Context(), clone, repoObj)
	if err != nil || synced {
		t.Errorf("gogit.IsSync() after upstream commit + fetch = (%v, %v), want (false, nil)", synced, err)
	}

	if err := gg.Pull(t.Context(), stream.FromNil(), clone, repoObj); err != nil {
		t.Fatalf("gogit.Pull() error = %v", err)
	}

	synced, err = gg.IsSync(t.Context(), clone, repoObj)
	if err != nil || !synced {
		t.Errorf("gogit.IsSync() after pull = (%v, %v), want (true, nil)", synced, err)
	}

	// check detached HEAD returns full 64-char SHA-256 hash
	cloneRepo := repoObj.(*git.Repository)
	wt, err := cloneRepo.Worktree()
	if err != nil {
		t.Fatalf("cloneRepo.Worktree() error = %v", err)
	}
	if err := wt.Checkout(&git.CheckoutOptions{Hash: commitB}); err != nil {
		t.Fatalf("wt.Checkout(detached) error = %v", err)
	}

	detachedRef, err := gg.GetHeadRef(t.Context(), clone, repoObj)
	if err != nil {
		t.Fatalf("gogit.GetHeadRef(detached) error = %v", err)
	}
	if detachedRef != commitB.String() {
		t.Errorf("gogit.GetHeadRef(detached) = %q, want %q", detachedRef, commitB.String())
	}
}
