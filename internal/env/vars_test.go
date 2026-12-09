package env_test

//spellchecker:words reflect slices testing ggman internal
import (
	"reflect"
	"slices"
	"testing"

	"go.tkw01536.de/ggman/internal/env"
)

//spellchecker:words GGROOT GGNORM USERPROFILE GGMAN PATHEXT

func TestReadVariables(t *testing.T) {
	// set fake environment variables for test
	t.Setenv("PATH", "/fake/path")
	t.Setenv("PATHEXT", ".EXE;.CMD")
	t.Setenv("HOME", "/fake/home")
	t.Setenv("USERPROFILE", "/fake/home")
	t.Setenv("GGROOT", "/fake/ggroot")
	t.Setenv("GGMAN_CANFILE", "/fake/canfile")
	t.Setenv("GGNORM", "something-fake")

	got := env.ReadVariables()
	want := env.Variables{
		HOME:    "/fake/home",
		PATH:    "/fake/path",
		PATHEXT: ".EXE;.CMD",
		GGROOT:  "/fake/ggroot",
		CANFILE: "/fake/canfile",
		GGNORM:  "something-fake",
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReadVariables() = %v, want %v", got, want)
	}
}

func TestReadVariables_DefaultPATHEXT(t *testing.T) {
	t.Setenv("PATHEXT", "")

	got := env.ReadVariables()
	if got.PATHEXT != env.DefaultPATHEXT {
		t.Errorf("ReadVariables().PATHEXT = %q, want %q", got.PATHEXT, env.DefaultPATHEXT)
	}
}

func TestVariables_PathExts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		pathExt string
		want    []string
	}{
		{"empty falls back to defaults", "", []string{".COM", ".EXE", ".BAT", ".CMD"}},
		{"only semicolons falls back to defaults", ";;;", []string{".COM", ".EXE", ".BAT", ".CMD"}},
		{"parses standard PATHEXT", ".COM;.EXE;.BAT;.CMD", []string{".COM", ".EXE", ".BAT", ".CMD"}},
		{"normalizes missing dots and skips empty entries", "exe;;.cmd;", []string{".exe", ".cmd"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := (env.Variables{PATHEXT: tt.pathExt}).PathExts()
			if !slices.Equal(got, tt.want) {
				t.Errorf("Variables{PATHEXT: %q}.PathExts() = %v, want %v", tt.pathExt, got, tt.want)
			}
		})
	}
}
