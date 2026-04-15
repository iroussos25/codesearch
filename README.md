# codesearch

[![CI](https://github.com/iroussos25/codesearch/actions/workflows/ci.yml/badge.svg)](https://github.com/iroussos25/codesearch/actions/workflows/ci.yml)

A fast, concurrent code search tool written in Go. It recursively searches files for a regex pattern using a bounded worker pool — real parallelism, not just goroutine-per-file. Built as a portfolio piece to demonstrate Go fundamentals: concurrency with goroutines and channels, the standard library, table-driven tests, and clean CLI design.

## Installation

```bash
go install github.com/iroussos25/codesearch@latest
```

Or clone and build locally:

```bash
git clone https://github.com/iroussos25/codesearch.git
cd codesearch
go build -o codesearch .
```

## Usage

```bash
# Search for "TODO" in the current directory
codesearch --pattern "TODO"

# Search Go and TypeScript files in a specific path
codesearch --pattern "TODO" --path ./src --ext .go,.ts

# Regex: find all function declarations in Go files
codesearch --pattern "func\s+\w+" --ext .go

# Output as JSON (pipe to jq, feed to another tool, etc.)
codesearch --pattern "import" --ext .ts --json

# Show stats: files searched, matches found, time elapsed
codesearch --pattern "TODO" --stats

# Control parallelism (default: number of CPU cores)
codesearch --pattern "TODO" --workers 4
```

### Example Output

```
$ codesearch --pattern "goroutine|channel" --ext .go --stats

search/search.go:41: // pattern, and send results back on a results channel.
search/search.go:69: // paths is the channel that the directory walker sends file paths into.
search/search.go:73: // results is the channel workers send matches into.
search/search.go:76: // --- Walk the directory tree in its own goroutine ---
search/search.go:77: // This feeds file paths into the paths channel.
search/search.go:126: // Close the results channel once all workers finish.
search/search.go:132: // --- Collect results from the channel ---

--- search stats ---
Files searched: 4
Matches found:  7
Time elapsed:   0.003s
```

## Options

| Flag | Default | Description |
|------|---------|-------------|
| `--pattern` | *(required)* | Search pattern (string or regex) |
| `--path` | `.` | Root directory to search |
| `--ext` | *(all files)* | Comma-separated extensions (e.g. `.go,.ts`) |
| `--ignore` | `node_modules,.git,vendor,dist,build` | Directories to skip |
| `--json` | `false` | Output results as JSON |
| `--workers` | CPU core count | Number of parallel workers |
| `--stats` | `false` | Print search statistics |

## Architecture

```
main.go          CLI flag parsing, orchestration
search/search.go Worker pool, WalkDir, channel-based result collection
output/output.go Plain text and JSON formatting
```

**Concurrency model:** A single goroutine walks the directory tree and feeds file paths into a buffered channel. A fixed pool of worker goroutines reads from that channel, scans each file line-by-line with a compiled regex, and sends matches into a results channel. The main goroutine collects from the results channel. A `sync.WaitGroup` coordinates shutdown: when all workers finish, the results channel closes, and collection completes.

This bounded approach avoids the pitfalls of spawning a goroutine per file (file descriptor exhaustion, excessive context switching) while still achieving real parallelism across CPU cores.

## Testing

```bash
go test ./... -v
```

Tests use table-driven patterns with temporary file trees. Coverage includes:
- Simple and regex pattern matching
- Extension filtering
- Directory ignore rules
- Binary file detection and skipping
- Invalid regex error handling
- Single-worker (sequential) mode

## Benchmark: Parallel vs Sequential

Searching 11,776 files for `import` (42,756 matches) on an 8-core machine, both runs with warm filesystem cache:

| Mode | Workers | Time |
|------|---------|------|
| Sequential | 1 | 1.723s |
| Parallel (default) | 8 | 0.543s |

**~3.2x speedup** on a warm cache, where disk I/O is not the bottleneck. On a cold cache (files not yet in RAM) the gap is far larger — the sequential run must wait on disk between every file read, while the worker pool keeps the pipeline saturated across all cores.

```bash
# Reproduce it yourself:
codesearch --pattern "import" --path ./your-project --workers 1 --stats
codesearch --pattern "import" --path ./your-project --stats
```

## Author

**Giannis Roussos** — [Portfolio](https://giannisroussos.com)
