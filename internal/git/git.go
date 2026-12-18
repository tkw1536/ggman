// Package git contains an implementation of git functionality.
//
// The Git interface provides a usable interface to git functionality.
// Implementations automatically choose between using an os/exec call to a native "git" executable,
// or using a pure golang git implementation (go-git).
package git

//spellchecker:words context errors pkglib stream
import (
	"context"
	"errors"

	"go.tkw01536.de/pkglib/stream"
)

//spellchecker:words gitgit gogit

// Git represents a goroutine-safe, initialization-free interface for interacting with git repositories.
//
// Using a Git can be as simple as:
//
//	err := g.Pull(ctx, stream.NewEnvIOStream(), "/home/user/Projects/gitforge.example/hello/world")
type Git interface {
	// IsRepository checks if the directory at localPath is the root of a git repository.
	IsRepository(ctx context.Context, localPath string) bool

	// IsRepositoryQuick efficiently checks if the directory at localPath contains a repository.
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
	// If extraArgs is non-empty and extra arguments are not supported by this implementation, returns ErrArgumentsUnsupported.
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

	// GetAllRemotes is like GetRemote but returns all remotes of the repository at clonePath.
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

// NewGit returns a [Git] implementation that uses a native git executable found in path,
// or falls back to the pure-Go implementation if none is found.
func NewGit(path string, exts []string) Git {
	gg := &gitgit{searchPath: path, exts: exts}
	if gg.Init() == nil {
		return gg
	}
	return gogit{}
}

// NewGoGit returns a [Git] implementation with no external dependencies (pure Go).
func NewGoGit() Git {
	return gogit{}
}

var (
	errRemoteNotFound = errors.New("failed to find remote")
	errNoRemoteURL    = errors.New("failed to find remote URL")
)
