package env

//spellchecker:words context errors path filepath strings ggman internal walker pkglib exit
import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"go.tkw01536.de/ggman/internal/git"
	"go.tkw01536.de/ggman/internal/path"
	"go.tkw01536.de/ggman/internal/walker"
	"go.tkw01536.de/pkglib/exit"
	"go.tkw01536.de/pkglib/fsx"
)

//spellchecker:words worktree canonicalized canonicalize CANFILE workdir GGNORM GGROOT Wrapf wrapcheck recvcheck

// Env represents an environment to be used by ggman.
//
// The environment defines which git repositories are managed by ggman and where these are stored.
// It furthermore determines how a URL is canonicalized using a CanFile.
//
// An environment consists of four parts, each are defined as a part of this struct.
// See NewEnv on the defaults used by ggman.
type Env struct {
	// Git is a method of interacting with on-disk git repositories.
	Git git.Git

	// Vars are the values of environment variables.
	// These are used to conditionally initialize the root and CanFile values.
	Vars Variables

	// Root is the Root folder of the environment.
	// Repositories managed by ggman should be stored in this folder.
	// See the Local() method.
	Root string

	// Workdir is the working directory of this environment.
	Workdir string

	// Filter is an optional filter for the environment.
	// Repositories not matching the filter are considered to not be a part of the environment.
	// See the Repos() method.
	Filter Filter

	// CanFile is the CanFile used to canonicalize repositories.
	// See the Canonical() method.
	CanFile CanFile
}

// Normalization returns the path Normalization used by this environment.
func (env *Env) Normalization() path.Normalization {
	switch strings.ToLower(env.Vars.GGNORM) {
	case "exact", "none":
		return path.NoNorm
	case "fold":
		return path.FoldNorm
	default:
		return path.FoldPreferExactNorm
	}
}

// Parameters represent additional parameters to create a new environment.
type Parameters struct {
	Variables
	Workdir string
	Git     git.Git
}

// NewEnv returns a new Env that fulfills the requirement r.
//
// See methods LoadDefaultRoot() and LoadDefaultCanFile() for a description of default values.
//
// When a CanFile is requested, it will try to load the file pointed to by the GGMAN_CANFILE environment variable.
// If the variable does not exist, it will attempt to load the file ".ggman" in the users HOME directory.
// Failing to open a CanFile, e.g. because of invalid syntax, results in an error of type Error.
//
// If r.AllowsFilter is false, NoFilter should be passed for the filter argument.
// If r.AllowsFilter is true, a filter may be passed via the filter argument.
//
// This function is untested.
func NewEnv(r Requirement, params Parameters) (*Env, error) {
	g := params.Git
	if g == nil {
		g = git.NewGit(params.PATH, params.PathExts())
	}

	env := &Env{
		Git:     g,
		Vars:    params.Variables,
		Filter:  NoFilter,
		Workdir: params.Workdir,
	}

	if r.NeedsRoot || r.AllowsFilter { // AllowsFilter implies NeedsRoot
		if err := env.LoadDefaultRoot(); err != nil {
			return nil, err
		}
	}

	if r.NeedsCanFile {
		if _, err := env.LoadDefaultCANFILE(); err != nil {
			return nil, err
		}
	}

	return env, nil
}

var errMissingRoot = exit.NewErrorWithCode("failed to find GGROOT directory", ExitInvalidEnvironment)

// absRoot returns the absolute path to the root directory.
// If the root directory is not set, returns an error of type Error.
//
// This function is untested.
func (env *Env) absRoot() (string, error) {
	if env.Root == "" {
		return "", errMissingRoot
	}
	root, err := filepath.Abs(env.Root)
	if err != nil {
		return "", fmt.Errorf("%w: %w", errInvalidRoot, err)
	}
	return root, nil
}

// LoadDefaultRoot sets env.Root according to the environment variables in e.Vars.
// If e.Root is already set, does nothing and returns nil.
//
// If the GGROOT variable is set, it is used as the root directory.
// If it is not set, the subdirectory 'Projects' of the home directory is used.
//
// The root directory does not have to exist for this function to return nil.
// However if both GGROOT and Home are unset, this function returns an error of type Error.
func (env *Env) LoadDefaultRoot() error {
	if env.Root != "" {
		return nil
	}

	env.Root = env.Vars.GGROOT
	if env.Root != "" {
		return nil
	}

	if env.Vars.HOME == "" {
		return errMissingRoot
	}

	env.Root = filepath.Join(env.Vars.HOME, "Projects")
	return nil
}

// LoadDefaultCANFILE sets and returns env.CANFILE according to the environment variables in e.Vars.
// If the CANFILE is already set, immediately returns it.
//
// If the GGMAN_CANFILE variable is set, it will use it as a filepath to read the CanFile from.
// If it is not set it will attempt to load the file '.ggman' in the home directory.
// If neither is set, this function will load an in-memory default CanFile.
func (env *Env) LoadDefaultCANFILE() (cf CanFile, err error) {
	if env.CanFile != nil {
		return env.CanFile, nil
	}

	files := make([]string, 0, 2)
	if env.Vars.CANFILE != "" {
		files = append(files, env.Vars.CANFILE)
	}
	if env.Vars.HOME != "" {
		files = append(files, filepath.Join(env.Vars.HOME, ".ggman"))
	}

	// In order, if a file exists read it or fail.
	// If it doesn't exist continue to the next file.
	for _, file := range files {
		f, oErr := os.Open(file) /* #nosec G304 -- different files used by design */
		switch {
		case oErr == nil: // do nothing
		case errors.Is(oErr, fs.ErrNotExist):
			continue
		default:
			return nil, fmt.Errorf("unable to open CANFILE %q: %w", file, oErr)
		}
		defer func() {
			errClose := f.Close()
			if errClose == nil {
				return
			}
			if err == nil {
				err = errClose
			}
		}()
		if _, err := cf.ReadFrom(f); err != nil {
			return nil, err
		}
		env.CanFile = cf
		return cf, nil
	}

	cf.ReadDefault()
	env.CanFile = cf
	return cf, nil
}

var (
	errUnableToReadDirectory = errors.New("failed to read directory")
	errLocalUrlUnsupported   = errors.New("local URL not supported")
	errRefusingRelativeUrl   = errors.New("refusing to resolve local path for relative URL")

	// ErrUnableLocalPath should be used by callers to indicate that it was unable to get a local path.
	ErrUnableLocalPath = exit.NewErrorWithCode("failed to get local path", ExitInvalidRepo)
)

// Local returns the path that a repository named URL should be cloned to.
// Normalization of paths is controlled by the norm parameter.
func (env *Env) Local(url URL) (string, error) {
	root, err := env.absRoot()
	if err != nil {
		panic("Env.Local: Root not resolved")
	}

	if url.IsLocal() {
		return "", fmt.Errorf("%w: %s", errLocalUrlUnsupported, url)
	}
	if url.IsRelative() {
		return "", errRefusingRelativeUrl
	}

	path, err := path.JoinNormalized(env.Normalization(), root, url.Components()...)
	if err != nil {
		return "", fmt.Errorf("%w: %w", errUnableToReadDirectory, err)
	}
	return path, nil
}

const (
	// ExitZero indicates that no error occurred.
	// It is the zero value of type ExitCode.
	ExitZero exit.ExitCode = 0

	// ExitGeneric indicates a generic error occurred within this invocation.
	// This typically implies a subcommand-specific behavior wants to return failure to the caller.
	ExitGeneric exit.ExitCode = 1

	// ExitUnknownCommand indicates that the user attempted to call a subcommand that is not defined.
	ExitUnknownCommand exit.ExitCode = 2

	// ExitGeneralArguments indicates that the user attempted to pass invalid general arguments to the program.
	ExitGeneralArguments exit.ExitCode = 3
	// ExitCommandArguments indicates that the user attempted to pass invalid command-specific arguments to a subcommand.
	ExitCommandArguments exit.ExitCode = 4

	// ExitContext indicates an error with the underlying command context.
	ExitContext exit.ExitCode = 254

	// ExitPanic indicates that the go code called panic() inside the execution of the current program.
	// This typically implies a bug inside a program.
	ExitPanic exit.ExitCode = 255

	// ExitInvalidEnvironment indicates that the environment for the ggman command is setup incorrectly.
	// This typically means that the CANFILE or GGROOT is configured incorrectly, but could also indicate a different error.
	ExitInvalidEnvironment exit.ExitCode = 5

	// ExitInvalidRepo indicates that the user attempted to perform an operation on an invalid repository.
	// This typically means that the current directory is not inside GGROOT.
	ExitInvalidRepo exit.ExitCode = 6
)

var (
	errInvalidRoot = exit.NewErrorWithCode("failed to resolve root directory", ExitInvalidEnvironment)
	errNotResolved = exit.NewErrorWithCode("failed to resolve repository", ExitInvalidRepo)
)

// Abs returns the absolute path to path, unless it is already absolute.
// path is resolved relative to the working directory of this environment.
func (env *Env) Abs(path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}
	abs, err := filepath.Abs(filepath.Join(env.Workdir, path))
	if err != nil {
		return "", fmt.Errorf("failed to make absolute: %w", err)
	}
	return abs, nil
}

// atMaxIterCount is the maximum number of recursions for the At function.
// This prevents infinite loops in a symlinked filesystem.
const atMaxIterCount = 1000

// At returns the local path to a repository at the provided path, as well as the relative path within the repository.
// If the context expires before a repository is found, may return an error.
//
// The algorithm proceeds as follows:
//
// First check if there is a repository at the provided path.
// If there is a repository, returns it.
// If there is not, recursively try parent directories until outside of the root directory.
//
// Assumes that the root directory is set.
// If that is not the case, calls panic().
// If no repository is found, returns an error possible wrapping type Error.
func (env *Env) At(ctx context.Context, p string) (repo, worktree string, err error) {
	// Changes here should be reflected in AtRoot().
	root, err := env.absRoot()
	if err != nil {
		panic("Env.At: Root not resolved")
	}

	// find the absolute path that p points to
	// so that we can start searching
	absPath, err := env.Abs(p)
	if err != nil {
		return "", "", fmt.Errorf("%w %q", errNotResolved, p)
	}

	// start recursively searching, starting at 'absPath' doing at most count iterations.
	// the regular exit condition is that repo should be the root of a repository.
	// we additionally need to check that the path is inside of the root.
	repo = absPath
	count := atMaxIterCount
	for !env.Git.IsRepository(ctx, repo) {
		count--
		repo = filepath.Join(repo, "..")
		if !path.HasChild(root, repo) || root == "" || root == "/" || count == 0 {
			return "", "", fmt.Errorf("%w %q", errNotResolved, p)
		}
	}

	// we have found the worktree path and the repository.
	worktree, err = filepath.Rel(repo, absPath)
	if err != nil {
		return "", "", fmt.Errorf("%w %q", errNotResolved, root)
	}

	return
}

// AtRoot checks if the path p represents the root of a repository.
// If p is a relative path, it will be resolved relative to the current directory.
// If the context expires before a repository is found, may return an error.
//
// When true it returns the absolute path to p, and no error.
// When false, returns the empty string and no error.
// When something goes wrong, returns an error.
func (env *Env) AtRoot(ctx context.Context, p string) (repo string, err error) {
	// This function could check if At(p) returns worktree = "."
	// but that would create additional disk I/O!

	path, err := env.Abs(p)
	if err != nil {
		return "", fmt.Errorf("%w %q", errNotResolved, p)
	}

	if !env.Git.IsRepository(ctx, path) {
		return "", nil
	}

	return path, nil
}

// Canonical returns the canonical version of the URL url.
// This requires that CanFile is not nil.
// See the [url.CanonicalWith] method of URL.
//
// This function is untested.
func (env *Env) Canonical(url URL) string {
	if env.CanFile == nil {
		panic("Env.Canonical: CanFile is nil")
	}
	return url.CanonicalWith(env.CanFile)
}

// reposBufferSize is the (currently hard-coded) size for the cache of the Repos function.
// 200 should be larger than the largest number of repositories expected.
// Note that this is only an optimization, the algorithm should perform even for a non-buffered channel.
const reposBufferSize = 200

// reposMaxParallelScan is the maximum number of folders to scan concurrently.
// Set to 0 for unlimited.
const reposMaxParallelScan = 0

// RepoScores returns a list of local paths to all repositories in this Environment.
// It also returns their scores along with the repositories.
// resolved indicates if their final path should be resolved
//
// This method silently ignores all errors, including when the context expires.
//
// See the ScanReposScores() method for more control.
func (env *Env) RepoScores(ctx context.Context, resolved bool) ([]string, []float64) {
	// NOTE: This function is untested, because only the score-less variant is tested.
	repos, scores, _ := env.ScanReposScores(ctx, "", resolved)
	return repos, scores
}

// Repos returns a list of local paths to all repositories in this Environment.
// Resolved indicates if the final repository paths should be resolved.
// This method silently ignores all errors.
//
// See the ScanRepos() method for more control.
func (env *Env) Repos(ctx context.Context, resolved bool) []string {
	// NOTE: This function is untested, because ScanRepos() is tested.
	repos, _ := env.RepoScores(ctx, resolved)
	return repos
}

// ScanRepoScores scans for repositories in the provided folder that match the Filter of this environment.
// Resolved indicates if the paths returned should resolve the final path of repositories.
// Repositories are returned in order of their scores, which are returned in the second argument.
//
// When an error occurs, this function may still return a list of (incomplete) repositories along with an error.
func (env *Env) ScanReposScores(ctx context.Context, folder string, resolved bool) ([]string, []float64, error) {
	// NOTE: This function is untested, only ScanRepos() itself is tested
	if folder == "" {
		var err error
		folder, err = env.absRoot()
		if err != nil {
			panic("Env.Repos: Root not resolved")
		}
	}

	// grab extra candidates from the filter
	extraRoots := Candidates(env.Filter)
	n := 0
	for _, path := range extraRoots {
		if ok, err := fsx.IsDirectory(path, true); err == nil && ok {
			extraRoots[n] = path
			n++
		}
	}
	extraRoots = extraRoots[:n]

	extraFS := make([]walker.FS, len(extraRoots))
	for i, root := range extraRoots {
		extraFS[i] = walker.NewRealFS(root, true)
	}

	scanner := &walker.Walker[struct{}]{
		Process: walker.ScanProcess(func(path string, _ walker.FS, _ int) (score float64, cont bool, err error) {
			if env.Git.IsRepositoryQuick(ctx, path) {
				return env.Filter.Score(ctx, env, path), false, nil // never continue even if a repository does not match
			}
			return walker.ScanMatch(false), true, nil
		}),
		Params: walker.Params{
			Root: walker.NewRealFS(folder, true),

			ExtraRoots: extraFS,

			BufferSize:    reposBufferSize,
			MaxConcurrent: reposMaxParallelScan,
		},
	}

	err := scanner.Walk()
	return scanner.Paths(resolved), scanner.Scores(), err
}

// ScanRepos is like ScanReposScores, but returns only the first and last return value.
func (env *Env) ScanRepos(ctx context.Context, folder string, resolved bool) ([]string, error) {
	results, _, err := env.ScanReposScores(ctx, folder, resolved)
	return results, err
}

//spellchecker:words nosec
