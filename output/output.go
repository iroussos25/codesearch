package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/iroussos25/codesearch/search"
)

// PrintText writes results in the classic grep-style format:
//
//	filepath:linenum: matched line
func PrintText(w io.Writer, results []search.Result) {
	for _, r := range results {
		fmt.Fprintf(w, "%s:%d: %s\n", r.File, r.LineNumber, strings.TrimRight(r.Line, " \t"))
	}
}

// PrintJSON writes results as a JSON array.
func PrintJSON(w io.Writer, results []search.Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(results)
}

// PrintStats writes search statistics to the given writer.
func PrintStats(w io.Writer, stats search.Stats, elapsed float64) {
	fmt.Fprintf(w, "\n--- search stats ---\n")
	fmt.Fprintf(w, "Files searched: %d\n", stats.FilesSearched)
	fmt.Fprintf(w, "Matches found:  %d\n", stats.MatchesFound)
	fmt.Fprintf(w, "Time elapsed:   %.3fs\n", elapsed)
}
