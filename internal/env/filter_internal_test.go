package env

//spellchecker:words context reflect slices testing ggman internal pattern
import (
	"context"
	"reflect"
	"slices"
	"testing"

	"go.tkw01536.de/ggman/internal/pattern"
)

func TestNewPatternFilter(t *testing.T) {
	t.Parallel()

	type args struct {
		value string
		fuzzy bool
	}
	tests := []struct {
		name    string
		args    args
		wantPat *PatternFilter
	}{
		{
			"a/b (non-fuzzy)",
			args{"a/b", false},
			&PatternFilter{
				value:   "a/b",
				pattern: pattern.NewSplitGlobPattern("a/b", ComponentsOf, false),
			},
		},
		{
			"'' (non-fuzzy)",
			args{"", false},
			&PatternFilter{
				value:   "",
				pattern: pattern.NewSplitGlobPattern("", ComponentsOf, false),
			},
		},

		{
			"a/b (fuzzy)",
			args{"a/b", true},
			&PatternFilter{
				value:   "a/b",
				fuzzy:   true,
				pattern: pattern.NewSplitGlobPattern("a/b", ComponentsOf, true),
			},
		},
		{
			"'' (fuzzy)",
			args{"", true},
			&PatternFilter{
				value:   "",
				fuzzy:   true,
				pattern: pattern.NewSplitGlobPattern("", ComponentsOf, true),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotPat := NewPatternFilter(tt.args.value, tt.args.fuzzy)

			// .Split cannot be compared with reflect
			gotPat.pattern.Split = nil
			tt.wantPat.pattern.Split = nil

			if !reflect.DeepEqual(gotPat, tt.wantPat) {
				t.Errorf("NewPatternFilter() = %v, want %v", gotPat, tt.wantPat)
			}
		})
	}
}

func TestPatternFilter_String(t *testing.T) {
	t.Parallel()

	type fields struct {
		value   string
		pattern pattern.SplitPattern
	}
	tests := []struct {
		name   string
		fields fields
		want   string
	}{
		{
			"empty pattern",
			fields{
				value:   "",
				pattern: pattern.SplitPattern{},
			},
			"",
		},
		{
			"a/b pattern",
			fields{
				value:   "a/b",
				pattern: pattern.SplitPattern{},
			},
			"a/b",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pat := PatternFilter{
				value:   tt.fields.value,
				pattern: tt.fields.pattern,
			}
			if got := pat.String(); got != tt.want {
				t.Errorf("PatternFilter.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

type staticScoreFilter float64

func (s staticScoreFilter) Score(context.Context, *Env, string) float64 {
	return float64(s)
}

func Test_predicateFilter_Candidates(t *testing.T) {
	t.Parallel()

	want := []string{"/a", "/b"}
	pf := predicateFilter{
		Filter: PathFilter{Paths: want},
	}

	if got := pf.Candidates(); !slices.Equal(got, want) {
		t.Errorf("predicateFilter.Candidates() = %v, want %v", got, want)
	}

	pfNoCandidates := predicateFilter{
		Filter: NoFilter,
	}
	if got := pfNoCandidates.Candidates(); got != nil {
		t.Errorf("predicateFilter.Candidates() = %v, want nil", got)
	}
}

func Test_predicateFilter_Score(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		baseScore      float64
		includeTrue    bool
		includeFalse   bool
		predicateVal   bool
		wantScore      float64
		wantPredCalled bool
	}{
		{
			name:           "neither true nor false short-circuits without calling predicate",
			baseScore:      0.75,
			includeTrue:    false,
			includeFalse:   false,
			predicateVal:   true,
			wantScore:      FilterDoesNotMatch,
			wantPredCalled: false,
		},
		{
			name:           "non-matching base filter short-circuits without calling predicate",
			baseScore:      FilterDoesNotMatch,
			includeTrue:    true,
			includeFalse:   false,
			predicateVal:   true,
			wantScore:      FilterDoesNotMatch,
			wantPredCalled: false,
		},
		{
			name:           "both true and false short-circuits and returns base score",
			baseScore:      0.75,
			includeTrue:    true,
			includeFalse:   true,
			predicateVal:   false,
			wantScore:      0.75,
			wantPredCalled: false,
		},
		{
			name:           "includeTrue matches when predicate is true",
			baseScore:      0.5,
			includeTrue:    true,
			includeFalse:   false,
			predicateVal:   true,
			wantScore:      0.5,
			wantPredCalled: true,
		},
		{
			name:           "includeTrue rejects when predicate is false",
			baseScore:      0.5,
			includeTrue:    true,
			includeFalse:   false,
			predicateVal:   false,
			wantScore:      FilterDoesNotMatch,
			wantPredCalled: true,
		},
		{
			name:           "includeFalse matches when predicate is false",
			baseScore:      0.5,
			includeTrue:    false,
			includeFalse:   true,
			predicateVal:   false,
			wantScore:      0.5,
			wantPredCalled: true,
		},
		{
			name:           "includeFalse rejects when predicate is true",
			baseScore:      0.5,
			includeTrue:    false,
			includeFalse:   true,
			predicateVal:   true,
			wantScore:      FilterDoesNotMatch,
			wantPredCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			called := false
			pf := predicateFilter{
				Filter: staticScoreFilter(tt.baseScore),
				Predicate: func(*Env, string) bool {
					called = true
					return tt.predicateVal
				},
				IncludeTrue:  tt.includeTrue,
				IncludeFalse: tt.includeFalse,
			}

			got := pf.Score(t.Context(), nil, "/repo")
			if got != tt.wantScore {
				t.Errorf("Score() = %v, want %v", got, tt.wantScore)
			}
			if called != tt.wantPredCalled {
				t.Errorf("Predicate called = %v, want %v", called, tt.wantPredCalled)
			}
		})
	}
}
