//spellchecker:words mockenv
package mockenv

//spellchecker:words context strconv ggman internal pkglib stream
import (
	"context"
	"fmt"
	"io"
	"strconv"

	"go.tkw01536.de/ggman/internal/git"
	"go.tkw01536.de/pkglib/stream"
)

// DevGit is a version of a git.Git that runs all URLs via a translation mapping
// and can optionally silence standard error output.
// It otherwise wraps an underlying Git that is used for all operations.
//
// It is intended for use during testing.
// It should be used in git operations that would otherwise require a real remote repository.
type DevGit struct {
	// Git is the underlying git implementation used by this DevGit.
	git.Git

	// when set to true, silence standard error output for any operations.
	SilenceStderr bool

	// URLMap is the map that contains the mapping that URLs are mapped via.
	// Keys correspond to URLs passed to this DevGit.
	// Values take the form of url passed to the underlying Git.
	URLMap map[string]string
}

// stream returns a mapped version of stream to be used.
func (dp DevGit) stream(stream stream.IOStream) stream.IOStream {
	if dp.SilenceStderr {
		stream.Stderr = io.Discard
	}
	return stream
}

// Forward maps a URL passed to this DevGit into a URL to the underlying Git.
// When the url does not exist in the mapping, calls panic().
func (dp DevGit) Forward(url string) string {
	translated, hasURL := dp.URLMap[url]
	if !hasURL {
		panic("DevGit: " + strconv.Quote(url) + " has no forward mapping")
	}
	return translated
}

// Backward maps a URL passed to the underlying Git into a URL to this DevGit.
// When the url does not exist in the mapping, calls panic().
func (dp DevGit) Backward(url string) string {
	for translated, u := range dp.URLMap {
		if u == url {
			return translated
		}
	}
	panic(fmt.Sprintf("DevGit: %q has no reverse mapping", url))
}

// Clone translates remoteURI and calls Clone on the underlying Git.
func (dp DevGit) Clone(ctx context.Context, stream stream.IOStream, remoteURI, clonePath string, extraArgs ...string) error {
	err := dp.Git.Clone(ctx, dp.stream(stream), dp.Forward(remoteURI), clonePath, extraArgs...)
	if err != nil {
		return fmt.Errorf("%q: failed to clone: %w", remoteURI, err)
	}
	return nil
}

// Fetch calls Fetch on the underlying Git.
func (dp DevGit) Fetch(ctx context.Context, stream stream.IOStream, clonePath string) error {
	err := dp.Git.Fetch(ctx, dp.stream(stream), clonePath)
	if err != nil {
		return fmt.Errorf("%q: failed to fetch: %w", clonePath, err)
	}
	return nil
}

// Pull calls Pull on the underlying Git.
func (dp DevGit) Pull(ctx context.Context, stream stream.IOStream, clonePath string) error {
	err := dp.Git.Pull(ctx, dp.stream(stream), clonePath)
	if err != nil {
		return fmt.Errorf("%q: failed to pull: %w", clonePath, err)
	}
	return nil
}

// GetRemote calls GetRemote on the underlying Git and translates the returned URL.
func (dp DevGit) GetRemote(ctx context.Context, clonePath, name string) (string, error) {
	uri, err := dp.Git.GetRemote(ctx, clonePath, name)
	if err != nil {
		return "", fmt.Errorf("%q: failed to get remote %q: %w", clonePath, name, err)
	}
	return dp.Backward(uri), nil
}

// GetAllRemotes calls GetAllRemotes on the underlying Git and translates the returned URLs.
func (dp DevGit) GetAllRemotes(ctx context.Context, clonePath string) (map[string]string, error) {
	remotes, err := dp.Git.GetAllRemotes(ctx, clonePath)
	if err != nil {
		return nil, fmt.Errorf("%q: failed to get remotes: %w", clonePath, err)
	}
	for k, v := range remotes {
		remotes[k] = dp.Backward(v)
	}
	return remotes, nil
}

// UpdateRemotes translates URLs before and after calling updateFunc on the underlying Git.
func (dp DevGit) UpdateRemotes(ctx context.Context, clonePath string, updateFunc func(url, name string) (string, error)) error {
	err := dp.Git.UpdateRemotes(ctx, clonePath, func(url, name string) (string, error) {
		newURL, err := updateFunc(dp.Backward(url), name)
		if err != nil {
			return "", err
		}
		return dp.Forward(newURL), nil
	})
	if err != nil {
		return fmt.Errorf("%q: failed to update remotes: %w", clonePath, err)
	}
	return nil
}

// FindUnusedRemotes calls FindUnusedRemotes on the underlying Git and translates the returned URLs.
func (dp DevGit) FindUnusedRemotes(ctx context.Context, clonePath string) (map[string][]string, error) {
	unused, err := dp.Git.FindUnusedRemotes(ctx, clonePath)
	if err != nil {
		return nil, fmt.Errorf("%q: failed to find unused remotes: %w", clonePath, err)
	}
	for k := range unused {
		for i := range unused[k] {
			unused[k][i] = dp.Backward(unused[k][i])
		}
	}
	return unused, nil
}

func init() {
	var _ git.Git = (*DevGit)(nil)
}
