package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/iroussos25/codesearch/output"
	"github.com/iroussos25/codesearch/search"
)

func main() {
	pattern := flag.String("pattern", "", "search pattern (string or regex, required)")
	path := flag.String("path", ".", "root directory to search")
	ext := flag.String("ext", "", "comma-separated file extensions to include (e.g. .go,.ts)")
	ignore := flag.String("ignore", "node_modules,.git,vendor,dist,build", "comma-separated directories to skip")
	jsonOut := flag.Bool("json", false, "output results as JSON")
	workers := flag.Int("workers", 0, "number of parallel workers (default: number of CPU cores)")
	stats := flag.Bool("stats", false, "print search statistics (files searched, matches, time)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "codesearch - fast concurrent code search\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n  codesearch --pattern <regex> [options]\n\n")
		fmt.Fprintf(os.Stderr, "Examples:\n")
		fmt.Fprintf(os.Stderr, "  codesearch --pattern \"TODO\" --path ./src\n")
		fmt.Fprintf(os.Stderr, "  codesearch --pattern \"func\\s+\\w+\" --ext .go --stats\n")
		fmt.Fprintf(os.Stderr, "  codesearch --pattern \"import\" --ext .ts,.js --json\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if *pattern == "" {
		fmt.Fprintln(os.Stderr, "error: --pattern is required")
		flag.Usage()
		os.Exit(1)
	}

	// Parse comma-separated extensions.
	var extensions []string
	if *ext != "" {
		for _, e := range strings.Split(*ext, ",") {
			e = strings.TrimSpace(e)
			if e != "" {
				extensions = append(extensions, e)
			}
		}
	}

	// Parse comma-separated ignore dirs.
	var ignoreDirs []string
	for _, d := range strings.Split(*ignore, ",") {
		d = strings.TrimSpace(d)
		if d != "" {
			ignoreDirs = append(ignoreDirs, d)
		}
	}

	opts := search.Options{
		Pattern:    *pattern,
		Path:       *path,
		Extensions: extensions,
		IgnoreDirs: ignoreDirs,
		Workers:    *workers,
	}

	start := time.Now()

	results, searchStats, err := search.Run(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	elapsed := time.Since(start).Seconds()

	if *jsonOut {
		if err := output.PrintJSON(os.Stdout, results); err != nil {
			fmt.Fprintf(os.Stderr, "error writing JSON: %v\n", err)
			os.Exit(1)
		}
	} else {
		output.PrintText(os.Stdout, results)
	}

	if *stats {
		output.PrintStats(os.Stderr, searchStats, elapsed)
	}
}
