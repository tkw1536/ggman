package git

//spellchecker:words context errors exec path filepath runtime pkglib exit stream
import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"go.tkw01536.de/pkglib/exit"
	"go.tkw01536.de/pkglib/stream"
)

//spellchecker:words gitgit gogit nosec

// gitgit implements [Git] by delegating supported operations (Clone, Fetch, Pull, IsDirty)
// to a native git executable, while falling back to the embedded [gogit] implementation for everything else.
//
// Callers must populate searchPath (and exts on Windows) and call [gitgit.Init] before invoking other methods.
type gitgit struct {
	gogit

	searchPath string   // $PATH-formatted list of directories to search for git during Init
	exts       []string // executable extensions (e.g. ".exe") to check on Windows during Init
	gitPath    string   // resolved path to the git executable, populated by Init
}

func (gg *gitgit) GitPath() string {
	return gg.gitPath
}

func (gg *gitgit) Init() (err error) {
	gg.gitPath, err = gg.findGit()
	return
}

func (gg *gitgit) findGit() (git string, err error) {
	if runtime.GOOS == "windows" {
		return gg.findGitByExtension(gg.exts)
	}
	return gg.findGitByMode()
}

// findGitByMode finds git by finding a file named 'git' with executable flag set.
func (gg *gitgit) findGitByMode() (git string, err error) {
	// this code has been adapted from exec.LookPath in the standard library
	// it allows using a more generic path variables
	for _, dir := range filepath.SplitList(gg.searchPath) {
		if dir == "" { // unix shell behavior
			dir = "."
		}
		candidate := filepath.Join(dir, "git")
		d, err := os.Stat(candidate)
		if err != nil {
			continue
		}
		if m := d.Mode(); !m.IsDir() && m&0111 != 0 {
			return candidate, nil
		}
	}
	return "", exec.ErrNotFound
}

// findGitByExtension finds the git executable by looking for a non-directory file
// named "git<ext>" (or "git.<ext>") across gg.searchPath, checking extensions in order.
func (gg *gitgit) findGitByExtension(exts []string) (git string, err error) {
	// this code has been adapted from exec.LookPath in the standard library
	// it allows using a more generic path variables
	normExts := make([]string, 0, len(exts))
	for _, ext := range exts {
		if ext == "" {
			continue
		}
		if ext[0] != '.' {
			ext = "." + ext
		}
		normExts = append(normExts, ext)
	}

	for _, dir := range filepath.SplitList(gg.searchPath) {
		if dir == "" { // unix shell behavior
			dir = "."
		}
		for _, ext := range normExts {
			candidate := filepath.Join(dir, "git"+ext)
			d, err := os.Stat(candidate)
			if err != nil || d.IsDir() {
				continue
			}
			return candidate, nil
		}
	}
	return "", exec.ErrNotFound
}

func (gg *gitgit) Clone(ctx context.Context, stream stream.IOStream, remoteURI, clonePath string, extraArgs ...string) error {
	if err := gg.prepareClone(clonePath); err != nil {
		return err
	}

	gitArgs := append([]string{"clone", remoteURI, clonePath}, extraArgs...)

	cmd := exec.CommandContext(ctx, gg.gitPath, gitArgs...) /* #nosec G204  -- user-controlled by design */
	cmd.Stdin = stream.Stdin
	cmd.Stdout = stream.Stdout
	cmd.Stderr = stream.Stderr

	// run the underlying command, but treat ExitError specially by turning it into a ExitError
	err := cmd.Run()

	if exitError, ok := errors.AsType[*exec.ExitError](err); ok {
		err = exit.FromExitError(exitError)
	}

	if err != nil {
		return fmt.Errorf("failed to clone: %w", err)
	}
	return nil
}

func (gg *gitgit) Fetch(ctx context.Context, stream stream.IOStream, clonePath string) error {
	if !gg.IsRepository(ctx, clonePath) {
		return ErrNotARepository
	}

	cmd := exec.CommandContext(ctx, gg.gitPath, "fetch", "--all") /* #nosec G204  -- gitPath user-controlled by design */
	cmd.Dir = clonePath
	cmd.Stdin = stream.Stdin
	cmd.Stdout = stream.Stdout
	cmd.Stderr = stream.Stderr

	// run the underlying command, but treat ExitError specially by turning it into a ExitError
	err := cmd.Run()

	if exitError, ok := errors.AsType[*exec.ExitError](err); ok {
		err = exit.FromExitError(exitError)
	}
	if err != nil {
		return fmt.Errorf("failed to fetch: %w", err)
	}
	return nil
}

func (gg *gitgit) Pull(ctx context.Context, stream stream.IOStream, clonePath string) error {
	if !gg.IsRepository(ctx, clonePath) {
		return ErrNotARepository
	}

	cmd := exec.CommandContext(ctx, gg.gitPath, "pull") /* #nosec G204  -- gitPath user-controlled by design */
	cmd.Dir = clonePath
	cmd.Stdin = stream.Stdin
	cmd.Stdout = stream.Stdout
	cmd.Stderr = stream.Stderr

	// run the underlying command, but treat ExitError specially by turning it into a ExitError
	err := cmd.Run()

	if exitError, ok := errors.AsType[*exec.ExitError](err); ok {
		err = exit.FromExitError(exitError)
	}
	if err != nil {
		return fmt.Errorf("failed to pull: %w", err)
	}
	return nil
}

func (gg *gitgit) IsDirty(ctx context.Context, clonePath string) (dirty bool, err error) {
	if !gg.IsRepository(ctx, clonePath) {
		return false, ErrNotARepository
	}

	cmd := exec.CommandContext(ctx, gg.gitPath, "diff", "--quiet") /* #nosec G204 -- gitPath user-controlled by design */
	cmd.Dir = clonePath

	// run the underlying command
	err = cmd.Run()

	if exitError, ok := errors.AsType[*exec.ExitError](err); ok {
		// code 1: it is dirty
		if exitError.ExitCode() == 1 {
			return true, nil
		}
		err = exit.FromExitError(exitError)
	}
	if err != nil {
		return false, fmt.Errorf("%q: failed to check for dirty: %w", clonePath, err)
	}
	return false, nil
}

