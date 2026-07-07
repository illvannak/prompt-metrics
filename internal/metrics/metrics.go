// Package metrics computes length and repetition statistics for prompt files.
package metrics

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Prompt is a single named prompt loaded from disk.
type Prompt struct {
	Name string
	Text string
}

// Stats holds the derived metrics for one prompt.
type Stats struct {
	Name          string  `json:"name"`
	Chars         int     `json:"chars"`
	Words         int     `json:"words"`
	Lines         int     `json:"lines"`
	UniqueBigrams int     `json:"unique_bigrams"`
	Bigrams       int     `json:"bigrams"`
	Repetition    float64 `json:"repetition"`
	LongestLine   int     `json:"longest_line"`
}

var promptExts = map[string]bool{".txt": true, ".md": true, ".prompt": true}

// LoadDir reads every prompt file in dir and returns them sorted by name.
func LoadDir(dir string) ([]Prompt, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	prompts := make([]Prompt, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !promptExts[strings.ToLower(filepath.Ext(entry.Name()))] {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		prompts = append(prompts, Prompt{Name: entry.Name(), Text: string(data)})
	}
	sort.Slice(prompts, func(i, j int) bool { return prompts[i].Name < prompts[j].Name })
	return prompts, nil
}

// Tokenize lowercases text and splits it into alphanumeric word tokens.
func Tokenize(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '_'
	})
}

// BigramRepetition counts word bigrams and returns the share that repeat.
func BigramRepetition(tokens []string) (unique, total int, ratio float64) {
	if len(tokens) < 2 {
		return 0, 0, 0
	}
	seen := make(map[string]struct{}, len(tokens)-1)
	for i := 0; i+1 < len(tokens); i++ {
		seen[tokens[i]+"\x00"+tokens[i+1]] = struct{}{}
	}
	total = len(tokens) - 1
	unique = len(seen)
	ratio = 1 - float64(unique)/float64(total)
	return unique, total, ratio
}

// Analyze derives length and repetition metrics for one prompt.
func Analyze(p Prompt) Stats {
	trimmed := strings.TrimSpace(p.Text)
	tokens := Tokenize(p.Text)
	unique, total, ratio := BigramRepetition(tokens)
	lines := 0
	longest := 0
	if trimmed != "" {
		for _, line := range strings.Split(strings.TrimRight(p.Text, "\n"), "\n") {
			lines++
			if n := len([]rune(line)); n > longest {
				longest = n
			}
		}
	}
	return Stats{
		Name:          p.Name,
		Chars:         len([]rune(p.Text)),
		Words:         len(tokens),
		Lines:         lines,
		UniqueBigrams: unique,
		Bigrams:       total,
		Repetition:    ratio,
		LongestLine:   longest,
	}
}

// Top ranks stats by key and returns at most n entries.
func Top(stats []Stats, n int, key string) ([]Stats, error) {
	if n < 1 {
		return nil, errors.New("top must be at least 1")
	}
	byName := func(a, b Stats) bool { return a.Name < b.Name }
	less := byName
	switch key {
	case "repetition":
		less = func(a, b Stats) bool {
			if a.Repetition != b.Repetition {
				return a.Repetition > b.Repetition
			}
			return a.Name < b.Name
		}
	case "length":
		less = func(a, b Stats) bool {
			if a.Chars != b.Chars {
				return a.Chars > b.Chars
			}
			return a.Name < b.Name
		}
	case "words":
		less = func(a, b Stats) bool {
			if a.Words != b.Words {
				return a.Words > b.Words
			}
			return a.Name < b.Name
		}
	default:
		return nil, fmt.Errorf("unknown sort key %q", key)
	}
	out := make([]Stats, len(stats))
	copy(out, stats)
	sort.Slice(out, func(i, j int) bool { return less(out[i], out[j]) })
	if n < len(out) {
		out = out[:n]
	}
	return out, nil
}
