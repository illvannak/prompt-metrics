package metrics

import "testing"

func TestAnalyzeBlankPrompt(t *testing.T) {
	stats := Analyze(Prompt{Name: "empty.txt", Text: "  \n\n"})
	if stats.Words != 0 || stats.Lines != 0 || stats.Repetition != 0 {
		t.Fatalf("unexpected stats for blank prompt: %+v", stats)
	}
	if stats.LongestLine != 0 {
		t.Fatalf("LongestLine = %d, want 0", stats.LongestLine)
	}
}
