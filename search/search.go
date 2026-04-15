package search

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
)

// Result represents a single match found in a file.
type Result struct {
	File       string `json:"file"`
	LineNumber int    `json:"line_number"`
	Line       string `json:"line"`
	Match      string `json:"match"`
}

// Options configures the search behavior.
type Options struct {
	Pattern    string
	Path       string
	Extensions []string
	IgnoreDirs []string
	Workers    int
}

// Stats tracks search metrics.
type Stats struct {
	FilesSearched int
	MatchesFound  int
}

// Run performs a concurrent file search and returns all matches.
// It uses a worker pool with bounded concurrency: a fixed number of
// goroutines pull file paths from a channel, scan each file for the
// pattern, and send results back on a results channel.
func Run(opts Options) ([]Result, Stats, error) {
	re, err := regexp.Compile(opts.Pattern)
	if err != nil {
		return nil, Stats{}, fmt.Errorf("invalid pattern %q: %w", opts.Pattern, err)
	}

	workers := opts.Workers
	if workers <= 0 {
		workers = runtime.NumCPU()
	}

	// Build a set of directories to ignore for O(1) lookup.
	ignoreSet := make(map[string]bool, len(opts.IgnoreDirs))
	for _, d := range opts.IgnoreDirs {
		ignoreSet[d] = true
	}

	// Build a set of allowed extensions (empty means allow all).
	extSet := make(map[string]bool, len(opts.Extensions))
	for _, e := range opts.Extensions {
		ext := e
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		extSet[strings.ToLower(ext)] = true
	}

	// paths is the channel that the directory walker sends file paths into.
	// Workers read from it. Buffered to avoid blocking the walker.
	paths := make(chan string, workers*2)

	// results is the channel workers send matches into.
	results := make(chan Result, workers*2)

	// --- Walk the directory tree in its own goroutine ---
	// This feeds file paths into the paths channel.
	var walkErr error
	go func() {
		defer close(paths)
		walkErr = filepath.WalkDir(opts.Path, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil // skip files/dirs we can't read
			}

			// Skip ignored directories entirely.
			if d.IsDir() {
				if ignoreSet[d.Name()] {
					return filepath.SkipDir
				}
				return nil
			}

			// Filter by extension if any were specified.
			if len(extSet) > 0 && !extSet[strings.ToLower(filepath.Ext(path))] {
				return nil
			}

			paths <- path
			return nil
		})
	}()

	// --- Spawn the worker pool ---
	// Each worker reads paths, scans the file, sends results.
	var wg sync.WaitGroup
	var filesSearched int64
	var mu sync.Mutex // protects filesSearched only

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range paths {
				matches := searchFile(path, re)
				mu.Lock()
				filesSearched++
				mu.Unlock()
				for _, m := range matches {
					results <- m
				}
			}
		}()
	}

	// Close the results channel once all workers finish.
	go func() {
		wg.Wait()
		close(results)
	}()

	// --- Collect results from the channel ---
	var allResults []Result
	for r := range results {
		allResults = append(allResults, r)
	}

	if walkErr != nil {
		return allResults, Stats{}, walkErr
	}

	stats := Stats{
		FilesSearched: int(filesSearched),
		MatchesFound:  len(allResults),
	}

	return allResults, stats, nil
}

// searchFile scans a single file line by line and returns all matches.
func searchFile(path string, re *regexp.Regexp) []Result {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	// Detect binary files by reading the first 512 bytes.
	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil {
		return nil
	}
	for i := 0; i < n; i++ {
		if buf[i] == 0 {
			return nil // binary file, skip
		}
	}

	// Seek back to the start to scan line by line.
	if _, err := f.Seek(0, 0); err != nil {
		return nil
	}

	var results []Result
	scanner := bufio.NewScanner(f)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		loc := re.FindStringIndex(line)
		if loc != nil {
			results = append(results, Result{
				File:       path,
				LineNumber: lineNum,
				Line:       line,
				Match:      line[loc[0]:loc[1]],
			})
		}
	}

	return results
}
