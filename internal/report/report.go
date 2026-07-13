// Package report renders prompt metrics as a table or JSON.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/illvannak/prompt-metrics/internal/metrics"
)

// WriteTable renders stats as an aligned text table.
func WriteTable(w io.Writer, stats []metrics.Stats) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, "PROMPT\tWORDS\tCHARS\tLINES\tREPEAT\tLONGEST"); err != nil {
		return err
	}
	for _, s := range stats {
		row := fmt.Sprintf("%s\t%d\t%d\t%d\t%.2f\t%d", s.Name, s.Words, s.Chars, s.Lines, s.Repetition, s.LongestLine)
		if _, err := fmt.Fprintln(tw, row); err != nil {
			return err
		}
	}
	return tw.Flush()
}

// WriteJSON renders stats as an indented JSON array.
func WriteJSON(w io.Writer, stats []metrics.Stats) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(stats)
}
