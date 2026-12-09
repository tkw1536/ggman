// Package git contains an implementation of git functionality.
//
// The implementation consists of the Git interface and the Plumbing interface.
//
// The Git interface (and it's default instance Default) provide a usable interface to Git Functionality.
// The Git interface will automatically choose between using a os.Exec() call to a native "git" wrapper, or using a pure golang git implementation.
// This should be used directly by callers.
//
// The Plumbing interface provides more direct control over which interface is used to interact with repositories.
// Calls to a Plumbing typically place assumptions on the caller and require some setup.
// For this reason, implementation of the Plumbing interface are not exported.
package git

//spellchecker:words context errors path filepath sync ggman internal dirs pkglib stream
import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"go.tkw01536.de/ggman/internal/dirs"
	"go.tkw01536.de/pkglib/stream"
)

//spellchecker:words gitgit gogit

// Git represents a wrapper around a Plumbing instance.
// It is goroutine-safe and initialization free.
//
// As opposed to Plumbing, which poses certain requirements and assumptions on the caller, a Git does not.
// Using a Git can be as simple as:
//
//	err := git.Pull(stream.NewEnvIOStream(), "/home/user/Projects/gitforge.example/hello/world")
type Git interface {
	// Plumbing returns the plumbing used by this git.
	Plumbing() Plumbing

	// IsRepository checks if the directory at localPath is the root of a git repository.
	IsRepository(ctx context.Context, localPath string) bool

	// IsRepositoryQuick efficiently checks if the directly at localPath contains a repository.
	// It is like IsRepository, except that it returns false more quickly than IsRepository.
	IsRepositoryQuick(ctx context.Context, localPath string) bool

	// Clone clones a remote repository from remoteURI to clonePath.
	// May attempt to read credentials from stream.Stdin.
	// Writes to stream.Stdout and stream.Stderr.
	//
	// remoteURI is the remote git uri to clone the repository from.
	// clonePath is the local path to clone the repository to.
	// extraArgs are arguments as would be passed to a 'git clone' command.
	//
	// If there is already a repository at clonePath returns ErrCloneAlreadyExists.
	// If the underlying 'git' process exits abnormally, returns.
	// If extraArgs is non-empty and extra arguments are not supported by this Wrapper, returns ErrArgumentsUnsupported.
	// May return other error types for other errors.
	Clone(ctx context.Context, stream stream.IOStream, remoteURI, clonePath string, extraArgs ...string) error

	// GetHeadRef gets a resolved reference to head at the repository at clonePath.
	//
	// When getting the reference succeeded, returns err = nil.
	// If there is no repository at clonePath returns err = ErrNotARepository.
	// May return other error types for other errors.
	GetHeadRef(ctx context.Context, clonePath string) (ref string, err error)

	// Fetch fetches all remotes of the repository at clonePath.
	// May attempt to read credentials from stream.Stdin.
	// Writes to stream.Stdout and stream.Stderr.
	//
	// When fetching succeeded, returns nil.
	// If there is no repository at clonePath returns ErrNotARepository.
	// May return other error types for other errors.
	Fetch(ctx context.Context, stream stream.IOStream, clonePath string) error

	// Pull fetches the repository at clonePath and merges in changes where appropriate.
	// May attempt to read credentials from stream.Stdin.
	// Writes to stream.Stdout and stream.Stderr.
	//
	// When pulling succeeded, returns nil.
	// If there is no repository at clonePath returns ErrNotARepository.
	// May return other error types for other errors.
	Pull(ctx context.Context, stream stream.IOStream, clonePath string) error

	// GetRemote gets the url of the remote at clonePath.
	// Name is the name of the remote.
	// When empty, picks the primary remote, as determined by the underlying git implementation.
	// Typically this function returns the url of the tracked remote of the currently checked out branch or the 'origin' remote.
	// If no remote exists, an empty url is returned.
	//
	// If there is no repository at clonePath returns ErrNotARepository.
	// May return other error types for other errors.
	GetRemote(ctx context.Context, clonePath string, name string) (url string, err error)

	// Like GetRemote but returns all remotes of the repository at clonePath.
	GetAllRemotes(ctx context.Context, clonePath string) (remotes map[string]string, err error)

	// UpdateRemotes updates the urls of all remotes of the repository at clonePath.
	// updateFunc is a function that is called for each remote url to be updated.
	// It should return the new url corresponding to each old url.
	// If it returns a non-nil error, updating the current remote of the repository is instead aborted and error is returned.
	//
	// If there is no repository at clonePath returns ErrNotARepository.
	// May return other error types for other errors.
	UpdateRemotes(ctx context.Context, clonePath string, updateFunc func(url, name string) (newURL string, err error)) error

	// FindUnusedRemotes finds all unused remotes of the repository at clonePath.
	//
	// If there is no repository at clonePath returns ErrNotARepository.
	// May return other error types for other errors.
	FindUnusedRemotes(ctx context.Context, clonePath string) (unused map[string][]string, err error)

	// DeleteRemotes deletes the given remotes from the repository at clonePath.
	//
	// If there is no repository at clonePath returns ErrNotARepository.
	// May return other error types for other errors.
	DeleteRemotes(ctx context.Context, clonePath string, remotes ...string) (err error)

	// GetBranches gets the names of all branches contained in the repository at clonePath.
	//
	// If there is no repository at clonePath returns ErrNotARepository.
	// May return other error types for other errors.
	GetBranches(ctx context.Context, clonePath string) (branches []string, err error)

	// ContainsBranch checks if the repository at clonePath contains a branch with the provided name.
	//
	// If there is no repository at clonePath returns ErrNotARepository.
	// May return other error types for other errors.
	ContainsBranch(ctx context.Context, clonePath, branch string) (exists bool, err error)

	// IsDirty checks if the repository at clonePath contains uncommitted changes.
	//
	// If there is no repository at clonePath returns ErrNotARepository.
	// May return other error types for other errors.
	IsDirty(ctx context.Context, clonePath string) (dirty bool, err error)

	// IsSync checks if the repository at clonePath contains branches that are not yet synced with their upstream.
	//
	// If there is no repository at clonePath returns ErrNotARepository.
	// May return other error types for other errors.
	IsSync(ctx context.Context, clonePath string) (synced bool, err error)

	// GitPath returns the path to the git executable being used, if any.
	GitPath() string
}

// In particular, this function does not checks on the error values returned and passes them directly from the implementation to the caller.
func NewGitFromPlumbing(plumbing Plumbing, path string, exts []string) Git {
	return &defaultGitWrapper{git: plumbing, path: path, exts: exts}
}

type defaultGitWrapper struct {
	once sync.Once

	git  Plumbing
	path string   // the path to lookup 'git' in, if needed.
	exts []string // executable extensions to search on Windows.
}

func (impl *defaultGitWrapper) Plumbing() Plumbing {
	impl.ensureInit()
	return impl.git
}

func (impl *defaultGitWrapper) ensureInit() {
	impl.once.Do(func() {
		if impl.git != nil {
			return
		}

		// first try to use a gitgit
		impl.git = &gitgit{searchPath: impl.path, exts: impl.exts}
		if impl.git.Init() == nil {
			return
		}

		// then fallback to a gogit
		impl.git = &gogit{}
		if err := impl.git.Init(); err != nil {
			panic(err)
		}
	})
}

func (impl *defaultGitWrapper) IsRepository(ctx context.Context, localPath string) bool {
	impl.ensureInit()

	_, isRepo := impl.git.IsRepository(ctx, localPath)
	return isRepo
}

func (impl *defaultGitWrapper) IsRepositoryQuick(ctx context.Context, localPath string) bool {
	impl.ensureInit()

	if !impl.git.IsRepositoryUnsafe(ctx, localPath) { // IsRepositoryUnsafe may not return false negatives
		return false
	}

	return impl.IsRepository(ctx, localPath)
}

func (impl *defaultGitWrapper) Clone(ctx context.Context, stream stream.IOStream, remoteURI, clonePath string, extraArgs ...string) error {
	impl.ensureInit()

	// check if the repository already exists
	if _, isRepo := impl.git.IsRepository(ctx, clonePath); isRepo {
		return ErrCloneAlreadyExists
	}

	// make the parent directory to clone the repository into
	if err := os.MkdirAll(filepath.Join(clonePath, ".."), dirs.NewModBits); err != nil {
		return fmt.Errorf("failed to create parent directory: %w", err)
	}

	// run the clone code and return
	err := impl.git.Clone(ctx, stream, remoteURI, clonePath, extraArgs...)
	if err != nil {
		return fmt.Errorf("failed to clone: %w", err)
	}
	return nil
}

func (impl *defaultGitWrapper) GetHeadRef(ctx context.Context, clonePath string) (ref string, err error) {
	impl.ensureInit()

	// check that the given folder is actually a repository
	repoObject, isRepo := impl.git.IsRepository(ctx, clonePath)
	if !isRepo {
		return "", ErrNotARepository
	}

	// and return the reference to the head
	ref, err = impl.git.GetHeadRef(ctx, clonePath, repoObject)
	if err != nil {
		return "", fmt.Errorf("failed to get head ref: %w", err)
	}
	return ref, nil
}

func (impl *defaultGitWrapper) Fetch(ctx context.Context, stream stream.IOStream, clonePath string) error {
	impl.ensureInit()

	// check that the given folder is actually a repository
	repoObject, isRepo := impl.git.IsRepository(ctx, clonePath)
	if !isRepo {
		return ErrNotARepository
	}

	err := impl.git.Fetch(ctx, stream, clonePath, repoObject)
	if err != nil {
		return fmt.Errorf("failed to fetch: %w", err)
	}
	return nil
}

func (impl *defaultGitWrapper) Pull(ctx context.Context, stream stream.IOStream, clonePath string) error {
	impl.ensureInit()

	// check that the given folder is actually a repository
	repoObject, isRepo := impl.git.IsRepository(ctx, clonePath)
	if !isRepo {
		return ErrNotARepository
	}

	err := impl.git.Pull(ctx, stream, clonePath, repoObject)
	if err != nil {
		return fmt.Errorf("failed to pull: %w", err)
	}
	return nil
}

var (
	errRemoteNotFound = errors.New("failed to find remote")
	errNoRemoteURL    = errors.New("failed to find remote URL")
)

func (impl *defaultGitWrapper) GetRemote(ctx context.Context, clonePath string, name string) (uri string, err error) {
	impl.ensureInit()

	// check that the given folder is actually a repository
	repoObject, isRepo := impl.git.IsRepository(ctx, clonePath)
	if !isRepo {
		err = ErrNotARepository
		return
	}

	// if no name is provided, use the canonical remote!
	if name == "" {
		_, uris, err := impl.git.GetCanonicalRemote(ctx, clonePath, repoObject)
		if err != nil {
			return "", fmt.Errorf("failed to get canonical remote: %w", err)
		}
		if len(uris) == 0 {
			return "", errNoRemoteURL
		}

		// use the first uri
		return uris[0], nil
	}

	// get all the remotes
	remotes, err := impl.git.GetRemotes(ctx, clonePath, repoObject)
	if err != nil {
		return "", fmt.Errorf("failed to get remotes: %w", err)
	}

	// pick the canonical one!
	urls, ok := remotes[name]
	if !ok {
		return "", fmt.Errorf("remote %q: %w", name, errRemoteNotFound)
	}
	if len(urls) == 0 {
		return "", fmt.Errorf("remote %q: %w", name, errNoRemoteURL)
	}

	return urls[0], nil
}

func (impl *defaultGitWrapper) GetAllRemotes(ctx context.Context, clonePath string) (remotes map[string]string, err error) {
	impl.ensureInit()

	// check that the given folder is actually a repository
	repoObject, isRepo := impl.git.IsRepository(ctx, clonePath)
	if !isRepo {
		return nil, ErrNotARepository
	}

	// get all the remotes from the underlying backend
	implRemotes, err := impl.git.GetRemotes(ctx, clonePath, repoObject)
	if err != nil {
		return nil, fmt.Errorf("failed to get remotes: %w", err)
	}

	// and use the first url for each remote
	remotes = make(map[string]string, len(implRemotes))
	for name, urls := range implRemotes {
		if len(urls) == 0 {
			continue
		}
		remotes[name] = urls[0]
	}
	return remotes, nil
}

func (impl *defaultGitWrapper) UpdateRemotes(ctx context.Context, clonePath string, updateFunc func(url, name string) (string, error)) (err error) {
	impl.ensureInit()

	// check that the given folder is actually a repository
	repoObject, isRepo := impl.git.IsRepository(ctx, clonePath)
	if !isRepo {
		return ErrNotARepository
	}

	// get all the remotes listed in the repository
	remotes, err := impl.git.GetRemotes(ctx, clonePath, repoObject)
	if err != nil {
		return fmt.Errorf("failed to get remotes: %w", err)
	}

	// iterate over all the remotes, and their URLs
	// then fix each url with the provided []env.CanLine
	// and store them again if we're not simulating

	for remoteName, urls := range remotes {
		canonURLs := make([]string, len(urls))
		for i, url := range urls {
			if canonURLs[i], err = updateFunc(url, remoteName); err != nil {
				return err
			}
		}

		err := impl.git.SetRemoteURLs(ctx, clonePath, repoObject, remoteName, canonURLs)
		if err != nil {
			return fmt.Errorf("failed to set remote URLs: %w", err)
		}
	}

	return
}

func (impl *defaultGitWrapper) FindUnusedRemotes(ctx context.Context, clonePath string) (unused map[string][]string, err error) {
	impl.ensureInit()

	// check that the given folder is actually a repository
	repoObject, isRepo := impl.git.IsRepository(ctx, clonePath)
	if !isRepo {
		return nil, ErrNotARepository
	}

	// get active remotes
	active, err := impl.git.GetRemotes(ctx, clonePath, repoObject)
	if err != nil {
		return nil, fmt.Errorf("failed to get all remotes: %w", err)
	}

	// get the used remotes
	used, err := impl.git.GetUsedRemotes(ctx, clonePath, repoObject)
	if err != nil {
		return nil, fmt.Errorf("failed to get used remotes: %w", err)
	}

	// and return them
	for _, remote := range used {
		delete(active, remote)
	}

	return active, nil
}

func (impl *defaultGitWrapper) DeleteRemotes(ctx context.Context, clonePath string, remotes ...string) (err error) {
	impl.ensureInit()

	// check that the given folder is actually a repository
	repoObject, isRepo := impl.git.IsRepository(ctx, clonePath)
	if !isRepo {
		return ErrNotARepository
	}

	for _, remote := range remotes {
		if err := impl.git.DeleteRemote(ctx, clonePath, repoObject, remote); err != nil {
			return fmt.Errorf("failed to delete remote: %w", err)
		}
	}

	return nil
}

func (impl *defaultGitWrapper) GetBranches(ctx context.Context, clonePath string) (branches []string, err error) {
	impl.ensureInit()

	// check that the given folder is actually a repository
	repoObject, isRepo := impl.git.IsRepository(ctx, clonePath)
	if !isRepo {
		return nil, ErrNotARepository
	}

	branches, err = impl.git.GetBranches(ctx, clonePath, repoObject)
	if err != nil {
		return nil, fmt.Errorf("failed to get branches: %w", err)
	}
	return branches, nil
}

func (impl *defaultGitWrapper) ContainsBranch(ctx context.Context, clonePath, branch string) (exists bool, err error) {
	impl.ensureInit()

	// check that the given folder is actually a repository
	repoObject, isRepo := impl.git.IsRepository(ctx, clonePath)
	if !isRepo {
		return false, ErrNotARepository
	}

	exists, err = impl.git.ContainsBranch(ctx, clonePath, repoObject, branch)
	if err != nil {
		return false, fmt.Errorf("failed to check for contained branch: %w", err)
	}
	return exists, nil
}

func (impl *defaultGitWrapper) IsDirty(ctx context.Context, clonePath string) (dirty bool, err error) {
	impl.ensureInit()

	// check that the given folder is actually a repository
	repoObject, isRepo := impl.git.IsRepository(ctx, clonePath)
	if !isRepo {
		return false, ErrNotARepository
	}

	dirty, err = impl.git.IsDirty(ctx, clonePath, repoObject)
	if err != nil {
		return false, fmt.Errorf("%q: failed to check for dirty: %w", clonePath, err)
	}
	return dirty, nil
}

func (impl *defaultGitWrapper) IsSync(ctx context.Context, clonePath string) (sync bool, err error) {
	impl.ensureInit()

	// check that the given folder is actually a repository
	repoObject, isRepo := impl.git.IsRepository(ctx, clonePath)
	if !isRepo {
		return false, ErrNotARepository
	}

	sync, err = impl.git.IsSync(ctx, clonePath, repoObject)
	if err != nil {
		return false, fmt.Errorf("%q: failed to check for sync: %w", clonePath, err)
	}
	return sync, nil
}

func (impl *defaultGitWrapper) GitPath() string {
	impl.ensureInit()

	gitgit, isGitGit := impl.git.(*gitgit)
	if !isGitGit {
		return ""
	}
	return gitgit.gitPath
}
