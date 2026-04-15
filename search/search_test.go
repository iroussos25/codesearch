package search

import (
	"os"
	"path/filepath"
	"testing"
)

// createTestTree builds a temporary directory with known files for testing.
// Returns the root path. The caller does NOT need to clean up — t.TempDir()
// handles that automatically.
func createTestTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	files := map[string]string{
		"main.go":              "package main\n\nfunc main() {\n\t// TODO: implement\n}\n",
		"utils.go":             "package main\n\nfunc helper() string {\n\treturn \"hello\"\n}\n",
		"README.md":            "# My Project\n\nThis is a TODO list app.\n",
		"src/handler.ts":       "export function handler() {\n  // TODO: fix this\n  return null;\n}\n",
		"vendor/dep.go":        "package dep\n// this should be ignored\n",
		"node_modules/junk.js": "// this should also be ignored\n",
	}

	for name, content := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Create a small binary file to test binary detection.
	binPath := filepath.Join(root, "image.png")
	if err := os.WriteFile(binPath, []byte{0x89, 0x50, 0x4E, 0x47, 0x00, 0x00}, 0o644); err != nil {
		t.Fatal(err)
	}

	return root
}

func TestRun(t *testing.T) {
	root := createTestTree(t)

	tests := []struct {
		name          string
		opts          Options
		wantMinMatch  int // at least this many matches
		wantMaxMatch  int // at most this many matches (-1 = no upper bound)
		wantErrSubstr string
	}{
		{
			name: "simple string match across all files",
			opts: Options{
				Pattern:    "TODO",
				Path:       root,
				IgnoreDirs: []string{"node_modules", "vendor"},
			},
			wantMinMatch: 3, // main.go, README.md, handler.ts
			wantMaxMatch: 3,
		},
		{
			name: "filter by .go extension",
			opts: Options{
				Pattern:    "TODO",
				Path:       root,
				Extensions: []string{".go"},
				IgnoreDirs: []string{"node_modules", "vendor"},
			},
			wantMinMatch: 1,
			wantMaxMatch: 1,
		},
		{
			name: "regex pattern matches function declarations",
			opts: Options{
				Pattern:    `func\s+\w+`,
				Path:       root,
				Extensions: []string{".go"},
				IgnoreDirs: []string{"node_modules", "vendor"},
			},
			wantMinMatch: 2, // func main, func helper
			wantMaxMatch: 2,
		},
		{
			name: "ignored dirs are skipped",
			opts: Options{
				Pattern:    "ignored",
				Path:       root,
				IgnoreDirs: []string{"node_modules", "vendor"},
			},
			wantMinMatch: 0,
			wantMaxMatch: 0,
		},
		{
			name: "no matches returns empty slice",
			opts: Options{
				Pattern:    "ZZZZNOTFOUND",
				Path:       root,
				IgnoreDirs: []string{},
			},
			wantMinMatch: 0,
			wantMaxMatch: 0,
		},
		{
			name: "binary file is skipped",
			opts: Options{
				Pattern:    "PNG",
				Path:       root,
				IgnoreDirs: []string{},
			},
			// The PNG magic bytes contain "PNG" but null bytes should cause skip.
			wantMinMatch: 0,
			wantMaxMatch: 0,
		},
		{
			name: "invalid regex returns error",
			opts: Options{
				Pattern:    "[invalid",
				Path:       root,
				IgnoreDirs: []string{},
			},
			wantErrSubstr: "invalid pattern",
		},
		{
			name: "worker count of 1 still works (sequential)",
			opts: Options{
				Pattern:    "TODO",
				Path:       root,
				Workers:    1,
				IgnoreDirs: []string{"node_modules", "vendor"},
			},
			wantMinMatch: 3,
			wantMaxMatch: 3,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			results, stats, err := Run(tc.opts)

			if tc.wantErrSubstr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tc.wantErrSubstr)
				}
				if !contains(err.Error(), tc.wantErrSubstr) {
					t.Fatalf("expected error containing %q, got: %v", tc.wantErrSubstr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(results) < tc.wantMinMatch {
				t.Errorf("expected at least %d matches, got %d", tc.wantMinMatch, len(results))
				for _, r := range results {
					t.Logf("  %s:%d %s", r.File, r.LineNumber, r.Line)
				}
			}

			if tc.wantMaxMatch >= 0 && len(results) > tc.wantMaxMatch {
				t.Errorf("expected at most %d matches, got %d", tc.wantMaxMatch, len(results))
				for _, r := range results {
					t.Logf("  %s:%d %s", r.File, r.LineNumber, r.Line)
				}
			}

			if stats.MatchesFound != len(results) {
				t.Errorf("stats.MatchesFound (%d) != len(results) (%d)", stats.MatchesFound, len(results))
			}

			if stats.FilesSearched == 0 && tc.wantMinMatch > 0 {
				t.Error("expected FilesSearched > 0")
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchSubstring(s, substr)
}

func searchSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
