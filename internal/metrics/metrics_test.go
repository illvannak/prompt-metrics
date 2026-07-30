package metrics

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTokenizeSplitsOnPunctuation(t *testing.T) {
	got := Tokenize("Summarize: the DOC, then list risks!")
	want := []string{"summarize", "the", "doc", "then", "list", "risks"}
	if len(got) != len(want) {
		t.Fatalf("got %d tokens, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("token %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestBigramRepetitionDetectsLoops(t *testing.T) {
	unique, total, ratio := BigramRepetition([]string{"a", "b", "a", "b", "a", "b"})
	if total != 5 {
		t.Fatalf("total = %d, want 5", total)
	}
	if unique != 2 {
		t.Fatalf("unique = %d, want 2", unique)
	}
	if ratio < 0.59 || ratio > 0.61 {
		t.Fatalf("ratio = %.2f, want about 0.60", ratio)
	}
}

func TestBigramRepetitionShortInput(t *testing.T) {
	unique, total, ratio := BigramRepetition([]string{"solo"})
	if unique != 0 || total != 0 || ratio != 0 {
		t.Fatalf("got (%d, %d, %.2f), want zeros", unique, total, ratio)
	}
}

func TestAnalyzeReportsLength(t *testing.T) {
	stats := Analyze(Prompt{Name: "a.txt", Text: "one two three\nfour five\n"})
	if stats.Words != 5 {
		t.Errorf("Words = %d, want 5", stats.Words)
	}
	if stats.Lines != 2 {
		t.Errorf("Lines = %d, want 2", stats.Lines)
	}
	if stats.LongestLine != 13 {
		t.Errorf("LongestLine = %d, want 13", stats.LongestLine)
	}
}

func TestLoadDirSkipsUnknownFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "keep.md"), []byte("hello world"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "skip.bin"), []byte("nope"), 0o644); err != nil {
		t.Fatal(err)
	}
	prompts, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(prompts) != 1 || prompts[0].Name != "keep.md" {
		t.Fatalf("got %+v, want only keep.md", prompts)
	}
}

func TestTopRanksAndLimits(t *testing.T) {
	stats := []Stats{
		{Name: "b.txt", Repetition: 0.10},
		{Name: "a.txt", Repetition: 0.40},
		{Name: "c.txt", Repetition: 0.25},
	}
	got, err := Top(stats, 2, "repetition")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "a.txt" || got[1].Name != "c.txt" {
		t.Fatalf("unexpected ranking: %+v", got)
	}
}

func TestTopRejectsBadInput(t *testing.T) {
	if _, err := Top(nil, 3, "nope"); err == nil {
		t.Fatal("expected error for unknown sort key")
	}
	if _, err := Top(nil, 0, "repetition"); err == nil {
		t.Fatal("expected error for zero top")
	}
}
