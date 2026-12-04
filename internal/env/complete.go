package env

//spellchecker:words context path filepath slices strings ggman internal pattern
import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"go.tkw01536.de/ggman/internal/pattern"
)

// Completion represents a single shell completion candidate with an optional description.
type Completion struct {
	Value       string
	Description string
}

// CompletePattern returns pattern completion candidates for repositories in this environment.
// If toComplete looks like a local filesystem path, isLocal is true and no candidates are returned,
// signaling callers to fall back to standard filesystem completion.
func (env *Env) CompletePattern(ctx context.Context, toComplete string) (completions []Completion, isLocal bool) {
	if toComplete != "" && ParseURL(toComplete).IsLocal() {
		return nil, true
	}

	if pattern.HasGlob(toComplete) {
		return nil, false
	}

	anchored := strings.HasPrefix(toComplete, "^")
	prefix := strings.ToLower(strings.TrimPrefix(toComplete, "^"))

	counts := make(map[string]int)
	firstFull := make(map[string]string)

	for _, repo := range env.Repos(ctx, false) {
		rel, err := filepath.Rel(env.Root, repo)
		if err != nil {
			continue
		}
		rel = filepath.ToSlash(rel)

		if anchored {
			if strings.HasPrefix(strings.ToLower(rel), prefix) {
				candidate := "^" + rel
				counts[candidate]++
				firstFull[candidate] = candidate
			}
			continue
		}

		parts := strings.Split(rel, "/")
		for i := range parts {
			candidate := strings.Join(parts[i:], "/")
			if !strings.HasPrefix(strings.ToLower(candidate), prefix) {
				continue
			}
			if _, ok := firstFull[candidate]; !ok {
				firstFull[candidate] = rel
			}
			counts[candidate]++
		}
	}

	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	completions = make([]Completion, 0, len(keys))
	for _, k := range keys {
		switch {
		case k == firstFull[k]:
			completions = append(completions, Completion{Value: k})
		case counts[k] == 1:
			completions = append(completions, Completion{Value: k, Description: firstFull[k]})
		default:
			completions = append(completions, Completion{Value: k, Description: fmt.Sprintf("%d repositories", counts[k])})
		}
	}

	return completions, false
}
