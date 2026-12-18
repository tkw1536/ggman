package git

//spellchecker:words context errors path filepath slices github plumbing ggman internal dirs pkglib exit stream
import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"go.tkw01536.de/ggman/internal/dirs"
	"go.tkw01536.de/pkglib/exit"
	"go.tkw01536.de/pkglib/fsx"
	"go.tkw01536.de/pkglib/stream"
)

//spellchecker:words worktree bref reflike gogit wrapf storer

// ErrArgumentsUnsupported is an error that is returned when arguments are not supported by a Git implementation.
var ErrArgumentsUnsupported = errors.New("git implementation does not support extra clone arguments")

type gogit struct{}

func (gogit) GitPath() string {
	return ""
}

func (gogit) openRepo(localPath string) (repo *git.Repository, err error) {
	defer func() {
		if r := recover(); r != nil {
			repo = nil
			err = ErrNotARepository
		}
	}()
	// go-git v6 opens paths with a bound os.Root filesystem, which refuses to follow
	// symlinks escaping the root; resolve symlinks first so linked repos still open.
	resolvedPath, err := filepath.EvalSymlinks(localPath)
	if err != nil {
		return nil, ErrNotARepository
	}
	repo, err = git.PlainOpen(resolvedPath)
	if err != nil {
		return nil, ErrNotARepository
	}
	return repo, nil
}

func (gg gogit) IsRepository(ctx context.Context, localPath string) bool {
	_, err := gg.openRepo(localPath)
	return err == nil
}

func (gg gogit) isRepositoryUnsafe(localPath string) bool {
	// path to .git
	gitPath := path.Join(localPath, ".git")

	// check that it exists and is a directory
	ok, _ := fsx.IsDirectory(gitPath, false)
	return ok
}

func (gg gogit) IsRepositoryQuick(ctx context.Context, localPath string) bool {
	if !gg.isRepositoryUnsafe(localPath) {
		return false
	}
	return gg.IsRepository(ctx, localPath)
}

func (gg gogit) prepareClone(clonePath string) error {
	if _, err := gg.openRepo(clonePath); err == nil {
		return ErrCloneAlreadyExists
	}
	if err := os.MkdirAll(filepath.Join(clonePath, ".."), dirs.NewModBits); err != nil {
		return fmt.Errorf("failed to create parent directory: %w", err)
	}
	return nil
}

func (gg gogit) GetHeadRef(ctx context.Context, clonePath string) (string, error) {
	repo, err := gg.openRepo(clonePath)
	if err != nil {
		return "", err
	}
	return gg.getHeadRef(clonePath, repo)
}

func (gogit) getHeadRef(clonePath string, repo *git.Repository) (string, error) {
	// first get the name of the current HEAD
	// or fail if that isn't possible
	head, err := repo.Head()
	if err != nil {
		return "", fmt.Errorf("failed to get head ref: %q: cannot resolve HEAD: %w", clonePath, err)
	}
	name := head.Name()

	// if we have a branch or a tag, return the reference to it
	if name.IsBranch() {
		return name.Short(), nil
	}

	// else just return the plain old hash
	return head.Hash().String(), nil
}

func (gogit) getRemotes(clonePath string, r *git.Repository) (remotes map[string][]string, err error) {
	// get all the remotes for the repository
	gitRemotes, err := r.Remotes()
	if err != nil {
		err = fmt.Errorf("%q: unable to get remotes: %w", clonePath, err)
		return
	}

	// make a map for remotes
	remotes = make(map[string][]string, len(gitRemotes))
	for _, r := range gitRemotes {
		cfg := r.Config()
		remotes[cfg.Name] = cfg.URLs
	}

	return
}

// originRemoteName is the name of the canonical remote.
const originRemoteName = "origin"

func (gg gogit) getCanonicalRemote(clonePath string, r *git.Repository) (name string, urls []string, err error) {
	// get a map of remotes
	remotes, err := gg.getRemotes(clonePath, r)
	if err != nil {
		err = fmt.Errorf("%q: unable to get remotes: %w", clonePath, err)
		return
	}

	// if we don't have any remotes we're done
	if len(remotes) == 0 {
		return
	}

	// if the current branch has a remote, use it
	name, _ = gg.getCurrentBranchRemote(r)
	if name != "" {
		urls = remotes[name]
		return
	}

	// else if we have an 'origin' remote we use that
	if originRemote, originRemoteExists := remotes[originRemoteName]; originRemoteExists {
		urls = originRemote
		name = originRemoteName
		return
	}

	// else randomly use the first remote that we have
	for rn, ru := range remotes {
		urls = ru
		name = rn
		return
	}

	panic("never reached")
}

func (gg gogit) GetRemote(ctx context.Context, clonePath string, name string) (string, error) {
	repo, err := gg.openRepo(clonePath)
	if err != nil {
		return "", err
	}

	if name == "" {
		_, uris, err := gg.getCanonicalRemote(clonePath, repo)
		if err != nil {
			return "", fmt.Errorf("failed to get canonical remote: %w", err)
		}
		if len(uris) == 0 {
			return "", errNoRemoteURL
		}
		return uris[0], nil
	}

	remotes, err := gg.getRemotes(clonePath, repo)
	if err != nil {
		return "", fmt.Errorf("failed to get remotes: %w", err)
	}

	urls, ok := remotes[name]
	if !ok {
		return "", fmt.Errorf("remote %q: %w", name, errRemoteNotFound)
	}
	if len(urls) == 0 {
		return "", fmt.Errorf("remote %q: %w", name, errNoRemoteURL)
	}

	return urls[0], nil
}

func (gg gogit) GetAllRemotes(ctx context.Context, clonePath string) (map[string]string, error) {
	repo, err := gg.openRepo(clonePath)
	if err != nil {
		return nil, err
	}

	implRemotes, err := gg.getRemotes(clonePath, repo)
	if err != nil {
		return nil, fmt.Errorf("failed to get remotes: %w", err)
	}

	remotes := make(map[string]string, len(implRemotes))
	for name, urls := range implRemotes {
		if len(urls) == 0 {
			continue
		}
		remotes[name] = urls[0]
	}
	return remotes, nil
}

func (gg gogit) UpdateRemotes(ctx context.Context, clonePath string, updateFunc func(url, name string) (string, error)) error {
	repo, err := gg.openRepo(clonePath)
	if err != nil {
		return err
	}

	remotes, err := gg.getRemotes(clonePath, repo)
	if err != nil {
		return fmt.Errorf("failed to get remotes: %w", err)
	}

	for remoteName, urls := range remotes {
		canonURLs := make([]string, len(urls))
		for i, url := range urls {
			if canonURLs[i], err = updateFunc(url, remoteName); err != nil {
				return err
			}
		}

		if err := gg.setRemoteURLs(clonePath, repo, remoteName, canonURLs); err != nil {
			return fmt.Errorf("failed to set remote URLs: %w", err)
		}
	}

	return nil
}

func (gg gogit) FindUnusedRemotes(ctx context.Context, clonePath string) (map[string][]string, error) {
	repo, err := gg.openRepo(clonePath)
	if err != nil {
		return nil, err
	}

	active, err := gg.getRemotes(clonePath, repo)
	if err != nil {
		return nil, fmt.Errorf("failed to get all remotes: %w", err)
	}

	used, err := gg.getUsedRemotes(clonePath, repo)
	if err != nil {
		return nil, fmt.Errorf("failed to get used remotes: %w", err)
	}

	for _, remote := range used {
		delete(active, remote)
	}

	return active, nil
}

func (gg gogit) DeleteRemotes(ctx context.Context, clonePath string, remotes ...string) error {
	repo, err := gg.openRepo(clonePath)
	if err != nil {
		return err
	}

	for _, remote := range remotes {
		if err := gg.deleteRemote(clonePath, repo, remote); err != nil {
			return fmt.Errorf("failed to delete remote: %w", err)
		}
	}

	return nil
}

func (gogit) getUsedRemotes(clonePath string, r *git.Repository) (remotes []string, err error) {
	config, err := r.Config()
	if err != nil {
		return nil, fmt.Errorf("%q: unable to get config: %w", clonePath, err)
	}

	branches, err := r.Branches()
	if err != nil {
		return nil, fmt.Errorf("%q: unable to get branches: %w", clonePath, err)
	}

	usedRemotes := make(map[string]struct{}, len(config.Remotes))

	if err := branches.ForEach(func(ref *plumbing.Reference) error {
		branchName := ref.Name().Short()

		// no config set.
		branchCfg, ok := config.Branches[branchName]
		if !ok || branchCfg.Remote == "" {
			return nil
		}

		usedRemotes[branchCfg.Remote] = struct{}{}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("%q: failed to iterate over branches: %w", clonePath, err)
	}

	// get the names of the used remotes
	remotes = make([]string, 0, len(usedRemotes))
	for remote := range usedRemotes {
		remotes = append(remotes, remote)
	}

	// sort for consistency
	slices.Sort(remotes)
	return remotes, nil
}

func (gogit) deleteRemote(clonePath string, r *git.Repository, remote string) (err error) {
	if err = r.DeleteRemote(remote); err != nil {
		return fmt.Errorf("failed to delete remote %q from %q: %w", remote, clonePath, err)
	}
	return nil
}

var errNotOnABranch = errors.New("failed to resolve branch: not on a branch")

func (gogit) getCurrentBranch(r *git.Repository) (name string, err error) {
	// determine the current head and name of it
	head, err := r.Head()
	if err != nil {
		err = fmt.Errorf("cannot resolve HEAD: %w", err)
		return
	}

	// ensure that it's a branch
	headName := head.Name()
	if !headName.IsBranch() {
		err = errNotOnABranch
		return
	}

	// return the name
	name = headName.Short()
	return
}

var errBranchNoRemote = errors.New("failed to find remote: branch does not have an associated remote")

func (gg gogit) getCurrentBranchRemote(r *git.Repository) (name string, err error) {
	// get the current branch
	branchName, err := gg.getCurrentBranch(r)
	if err != nil {
		err = fmt.Errorf("unable to get current branch: %w", err)
		return
	}

	// get its' configuration
	branch, err := r.Branch(branchName)
	if err != nil {
		err = fmt.Errorf("cannot find branch config: %w", err)
		return
	}

	// and check that the remote is non-empty
	name = branch.Remote
	if name == "" {
		err = errBranchNoRemote
		return
	}

	return
}

var errLengthMustBeEqual = errors.New("failed to set remote URL: length of old and new URLs must be identical")

func (gogit) setRemoteURLs(clonePath string, r *git.Repository, name string, urls []string) (err error) {
	// get the desired remote
	remote, err := r.Remote(name)
	if err != nil {
		err = fmt.Errorf("failed to find remote %q in %q: %w", name, clonePath, err)
		return
	}

	// fetch the current configuration
	cfg, err := r.Storer.Config()
	if err != nil {
		return
	}

	// get the current remotes
	remotes := cfg.Remotes[remote.Config().Name]

	// if they haven't changed, we can return immediately
	if slices.Equal(remotes.URLs, urls) {
		return nil
	}

	// check that they are of the new length
	if len(remotes.URLs) != len(urls) {
		return errLengthMustBeEqual
	}

	// Write back the URLs
	remotes.URLs = urls
	if err = r.SetConfig(cfg); err != nil {
		err = fmt.Errorf("%q: unable to store config: %w", clonePath, err)
		return
	}

	return
}

func (gg gogit) Clone(ctx context.Context, stream stream.IOStream, remoteURI, clonePath string, extraArgs ...string) error {
	if err := gg.prepareClone(clonePath); err != nil {
		return err
	}

	opts := &git.CloneOptions{URL: remoteURI, Progress: stream.Stderr}
	if len(extraArgs) > 0 {
		// only support "--branch <name>"; reject everything else
		if len(extraArgs) != 2 || extraArgs[0] != "--branch" || extraArgs[1] == "" {
			return ErrArgumentsUnsupported
		}
		opts.ReferenceName = plumbing.NewBranchReferenceName(extraArgs[1])
	}

	// run a plain git clone but intercept all errors
	_, err := git.PlainCloneContext(ctx, clonePath, opts)
	if err != nil {
		return fmt.Errorf("failed to clone: %w: %w", exit.NewErrorWithCode(fmt.Sprintf("failed to clone repository %q", remoteURI), 1), err)
	}

	return nil
}

func (gg gogit) Fetch(ctx context.Context, stream stream.IOStream, clonePath string) error {
	r, err := gg.openRepo(clonePath)
	if err != nil {
		return err
	}

	// list all of the remotes
	remotes, err := r.Remotes()
	if err != nil {
		return fmt.Errorf("failed to fetch: %w", err)
	}

	// fetch all of the remotes for this repository
	for _, remote := range remotes {
		// fetch and write out an 'already up-to-date'
		err = remote.FetchContext(ctx, &git.FetchOptions{Progress: stream.Stderr})
		err = ignoreErrUpToDate(stream, err)

		// fail on other errors
		if err != nil {
			return fmt.Errorf("failed to fetch: failed to fetch remote %q from %q: %w", remote.Config().Name, clonePath, err)
		}
	}

	return nil
}

func (gg gogit) Pull(ctx context.Context, stream stream.IOStream, clonePath string) error {
	r, err := gg.openRepo(clonePath)
	if err != nil {
		return err
	}

	// get the worktree
	w, err := r.Worktree()
	if err != nil {
		return fmt.Errorf("failed to pull: %q: unable to find worktree: %w", clonePath, err)
	}

	// do a git pull, and ignore error already up-to-date
	err = w.PullContext(ctx, &git.PullOptions{Progress: stream.Stderr})
	err = ignoreErrUpToDate(stream, err)
	if err != nil {
		return fmt.Errorf("failed to pull: %q: unable to pull: %w", clonePath, err)
	}

	return nil
}

func ignoreErrUpToDate(stream stream.IOStream, err error) error {
	if errors.Is(err, git.NoErrAlreadyUpToDate) {
		_, err = stream.Println(err.Error())
		if err != nil {
			err = fmt.Errorf("failed to print %w message: %w", git.NoErrAlreadyUpToDate, err)
		}
	}
	return err
}

func (gg gogit) GetBranches(ctx context.Context, clonePath string) ([]string, error) {
	r, err := gg.openRepo(clonePath)
	if err != nil {
		return nil, err
	}
	return gg.getBranches(clonePath, r)
}

func (gogit) getBranches(clonePath string, r *git.Repository) (branches []string, err error) {
	// list the branches
	branchRefs, err := r.Branches()
	if err != nil {
		return nil, fmt.Errorf("%q: unable to get branches: %w", clonePath, err)
	}
	defer branchRefs.Close()

	// get their names
	if err := branchRefs.ForEach(func(bref *plumbing.Reference) error {
		branches = append(branches, bref.Name().Short())
		return nil
	}); err != nil {
		return nil, fmt.Errorf("%q: failed iterate branch refs: %w", clonePath, err)
	}

	return
}

func (gg gogit) ContainsBranch(ctx context.Context, clonePath, branch string) (bool, error) {
	r, err := gg.openRepo(clonePath)
	if err != nil {
		return false, err
	}

	switch _, err := r.Branch(branch); {
	case errors.Is(err, git.ErrBranchNotFound):
		return false, nil
	case err == nil:
		return true, nil
	default:
		return false, fmt.Errorf("failed to check for contained branch: %q: unable to read branch %q: %w", clonePath, branch, err)
	}
}

func (gg gogit) IsDirty(ctx context.Context, clonePath string) (bool, error) {
	r, err := gg.openRepo(clonePath)
	if err != nil {
		return false, err
	}

	// get the worktree
	wt, err := r.Worktree()
	if err != nil {
		return false, fmt.Errorf("%q: failed to check for dirty: unable to get worktree: %w", clonePath, err)
	}

	// check the status
	status, err := wt.Status()
	if err != nil {
		return false, fmt.Errorf("%q: failed to check for dirty: unable to get status: %w", clonePath, err)
	}

	// return if it is dirty!
	return !status.IsClean(), nil
}

func (gg gogit) IsSync(ctx context.Context, clonePath string) (bool, error) {
	r, err := gg.openRepo(clonePath)
	if err != nil {
		return false, err
	}

	// get all the branches
	branches, err := gg.getBranches(clonePath, r)
	if err != nil {
		return false, fmt.Errorf("%q: failed to check for sync: unable to get branch names: %w", clonePath, err)
	}

	// check that all the upstream branches are synced!
	for _, b := range branches {
		src, dst, err := getTrackingRefs(r, b)
		if errors.Is(err, errNoUpstream) {
			continue // there is no upstream, that is ok!
		}
		if err != nil {
			return false, fmt.Errorf("%q: failed to check for sync: unable to get tracking refs: %w", clonePath, err)
		}
		srcRef, err := r.ResolveRevision(plumbing.Revision(src))
		if err != nil {
			return false, fmt.Errorf("%q: failed to check for sync: unable to resolve src revision: %w", clonePath, err)
		}
		dstRef, err := r.ResolveRevision(plumbing.Revision(dst))
		if err != nil {
			return false, fmt.Errorf("%q: failed to check for sync: unable to resolve destination revision: %w", clonePath, err)
		}
		if srcRef.String() != dstRef.String() {
			return false, nil
		}
	}
	return true, nil
}

var errNoUpstream = errors.New("failed to find upstream: no corresponding upstream to track")

// getTrackingRefs returns the src and dst upstream tracking refs for the provided branch.
// When the branch, or the upstream tracking refs do not exist, returns ErrNoUpstream.
func getTrackingRefs(repo *git.Repository, branch string) (src, dst plumbing.ReferenceName, err error) {
	br, err := repo.Branch(branch)
	if errors.Is(err, git.ErrBranchNotFound) {
		return "", "", errNoUpstream
	}
	if err != nil {
		return "", "", fmt.Errorf("unable to resolve branch %q: %w", branch, err)
	}
	if br.Remote == "" {
		return "", "", errNoUpstream
	}
	remote, err := repo.Remote(br.Remote)
	if err != nil {
		return "", "", fmt.Errorf("unable to resolve remote %q: %w", br.Remote, err)
	}
	for _, spec := range remote.Config().Fetch {
		if spec.Match(br.Merge) {
			return br.Merge, spec.Dst(br.Merge), nil
		}
	}
	return "", "", errNoUpstream
}

//spellchecker:words nosec
