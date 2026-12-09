package env_test

//spellchecker:words path filepath slices testing ggman internal testutil pkglib testlib
import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"go.tkw01536.de/ggman/internal/env"
	"go.tkw01536.de/ggman/internal/git"
	"go.tkw01536.de/ggman/internal/testutil"
	"go.tkw01536.de/pkglib/testlib"
)

//spellchecker:words gitforge githost

func TestEnv_CompletePattern(t *testing.T) {
	t.Parallel()

	root := testlib.TempDirAbs(t)
	makeRepo := func(parts ...string) {
		p := filepath.Join(append([]string{root}, parts...)...)
		if err := os.MkdirAll(p, 0750); err != nil {
			t.Fatalf("MkdirAll(%q) error = %v", p, err)
		}
		if testutil.NewTestRepoAt(p, "") == nil {
			t.Fatalf("NewTestRepoAt(%q) returned nil", p)
		}
	}

	makeRepo("gitforge.example", "hello", "world")
	makeRepo("githost.example", "hello", "world")
	makeRepo("server.com", "user", "repo")

	environment := &env.Env{
		Git:    git.NewGitFromPlumbing(nil, "", nil),
		Root:   root,
		Filter: env.NoFilter,
	}

	tests := []struct {
		name        string
		toComplete  string
		want        []env.Completion
		wantIsLocal bool
	}{
		{
			name:        "relative path is local",
			toComplete:  "./some/dir",
			want:        nil,
			wantIsLocal: true,
		},
		{
			name:        "parent path is local",
			toComplete:  "../other",
			want:        nil,
			wantIsLocal: true,
		},
		{
			name:        "absolute path is local",
			toComplete:  "/tmp/repo",
			want:        nil,
			wantIsLocal: true,
		},
		{
			name:        "file scheme is local",
			toComplete:  "file:///tmp/repo",
			want:        nil,
			wantIsLocal: true,
		},
		{
			name:        "glob pattern returns no completions",
			toComplete:  "hello/*",
			want:        nil,
			wantIsLocal: false,
		},
		{
			name:       "ambiguous suffix shows repository count",
			toComplete: "wor",
			want: []env.Completion{
				{Value: "world", Description: "2 repositories"},
			},
			wantIsLocal: false,
		},
		{
			name:       "unique suffix shows full path description",
			toComplete: "rep",
			want: []env.Completion{
				{Value: "repo", Description: "server.com/user/repo"},
			},
			wantIsLocal: false,
		},
		{
			name:       "case-insensitive host prefix",
			toComplete: "GIT",
			want: []env.Completion{
				{Value: "gitforge.example/hello/world"},
				{Value: "githost.example/hello/world"},
			},
			wantIsLocal: false,
		},
		{
			name:       "anchored prefix only matches full paths",
			toComplete: "^gitforge",
			want: []env.Completion{
				{Value: "^gitforge.example/hello/world"},
			},
			wantIsLocal: false,
		},
		{
			name:        "anchored suffix does not match non-root segment",
			toComplete:  "^world",
			want:        []env.Completion{},
			wantIsLocal: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, isLocal := environment.CompletePattern(t.Context(), tt.toComplete)
			if isLocal != tt.wantIsLocal {
				t.Errorf("isLocal = %v, want %v", isLocal, tt.wantIsLocal)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got = %v, want %v", got, tt.want)
			}
		})
	}
}
