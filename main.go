// Command pmetrics reports length and repetition metrics for prompt files.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/illvannak/prompt-metrics/internal/metrics"
	"github.com/illvannak/prompt-metrics/internal/report"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "pmetrics:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("pmetrics", flag.ContinueOnError)
	top := fs.Int("top", 10, "number of prompts to print")
	sortKey := fs.String("sort", "repetition", "ranking key: repetition, length or words")
	asJSON := fs.Bool("json", false, "emit JSON instead of a table")
	if err := fs.Parse(args); err != nil {
		return err
	}
	dir := fs.Arg(0)
	if dir == "" {
		return fmt.Errorf("usage: pmetrics <prompts-dir> [--top N]")
	}
	prompts, err := metrics.LoadDir(dir)
	if err != nil {
		return err
	}
	if len(prompts) == 0 {
		return fmt.Errorf("no prompt files found in %s", dir)
	}
	stats := make([]metrics.Stats, 0, len(prompts))
	for _, p := range prompts {
		stats = append(stats, metrics.Analyze(p))
	}
	ranked, err := metrics.Top(stats, *top, *sortKey)
	if err != nil {
		return err
	}
	if *asJSON {
		return report.WriteJSON(os.Stdout, ranked)
	}
	return report.WriteTable(os.Stdout, ranked)
}
