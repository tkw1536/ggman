//spellchecker:words walker
package walker_test

//spellchecker:words errors path filepath slices testing ggman internal walker pkglib testlib
import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"go.tkw01536.de/ggman/internal/walker"
	"go.tkw01536.de/pkglib/testlib"
)

func TestWalker_PathsScoresAndOrder(t *testing.T) {
	t.Parallel()

	root := testlib.TempDirAbs(t)
	dirs := []string{
		filepath.Join(root, "alpha"),
		filepath.Join(root, "beta"),
		filepath.Join(root, "gamma"),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0750); err != nil {
			t.Fatalf("MkdirAll(%q) error = %v", d, err)
		}
	}

	scores := map[string]float64{
		dirs[0]: 0.5,
		dirs[1]: 1.0,
		dirs[2]: 0.5,
	}

	w := &walker.Walker[struct{}]{
		Process: walker.ScanProcess(func(p string, _ walker.FS, _ int) (float64, bool, error) {
			if s, ok := scores[p]; ok {
				return s, false, nil
			}
			return -1, true, nil
		}),
		Params: walker.Params{
			Root: walker.NewRealFS(root, false),
		},
	}

	if err := w.Walk(); err != nil {
		t.Fatalf("Walk() error = %v", err)
	}

	wantPaths := []string{dirs[1], dirs[0], dirs[2]}
	wantScores := []float64{1.0, 0.5, 0.5}

	gotPaths := w.Paths(true)
	if !slices.Equal(gotPaths, wantPaths) {
		t.Errorf("Paths(true) = %v, want %v", gotPaths, wantPaths)
	}
	if gotUnresolved := w.Paths(false); !slices.Equal(gotUnresolved, wantPaths) {
		t.Errorf("Paths(false) = %v, want %v", gotUnresolved, wantPaths)
	}
	if gotResults := w.Results(); !slices.Equal(gotResults, wantPaths) {
		t.Errorf("Results() = %v, want %v", gotResults, wantPaths)
	}
	gotScores := w.Scores()
	if !slices.Equal(gotScores, wantScores) {
		t.Errorf("Scores() = %v, want %v", gotScores, wantScores)
	}

	// Verify returned slices are copies.
	gotPaths[0] = "mutated"
	gotScores[0] = -1
	if !slices.Equal(w.Paths(true), wantPaths) {
		t.Errorf("Paths() did not return a copy")
	}
	if !slices.Equal(w.Scores(), wantScores) {
		t.Errorf("Scores() did not return a copy")
	}
}

var errBoom = errors.New("boom")

func TestWalker_ErrorPropagation(t *testing.T) {
	t.Parallel()

	root := testlib.TempDirAbs(t)
	child := filepath.Join(root, "fail")
	if err := os.MkdirAll(child, 0750); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", child, err)
	}

	w := &walker.Walker[struct{}]{
		Process: walker.ScanProcess(func(p string, _ walker.FS, _ int) (float64, bool, error) {
			if p == child {
				return -1, false, errBoom
			}
			return -1, true, nil
		}),
		Params: walker.Params{
			Root: walker.NewRealFS(root, false),
		},
	}

	err := w.Walk()
	if !errors.Is(err, errBoom) {
		t.Errorf("Walk() error = %v, want %v", err, errBoom)
	}
}

func TestWalker_PanicsBeforeWalk(t *testing.T) {
	t.Parallel()

	t.Run("Paths panics before Walk", func(t *testing.T) {
		t.Parallel()

		defer func() {
			if recover() == nil {
				t.Error("Paths() did not panic before Walk()")
			}
		}()

		var w walker.Walker[struct{}]
		_ = w.Paths(true)
	})

	t.Run("Scores panics before Walk", func(t *testing.T) {
		t.Parallel()

		defer func() {
			if recover() == nil {
				t.Error("Scores() did not panic before Walk()")
			}
		}()

		var w walker.Walker[struct{}]
		_ = w.Scores()
	})
}
