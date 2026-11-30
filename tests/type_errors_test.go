package golden_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type rejectedProgram struct{ name, source, diagnostic string }

// Only the real CLI is used: no parser, checker or runtime implementation is imported.
func assertRejectedPrograms(t *testing.T, cases []rejectedProgram) {
	t.Helper()
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "invalid.lyn")
			if err := os.WriteFile(path, []byte(test.source), 0600); err != nil {
				t.Fatal(err)
			}
			for _, mode := range []struct {
				name      string
				transpile bool
			}{{"vm", false}, {"transpile", true}} {
				t.Run(mode.name, func(t *testing.T) {
					result := runCLI(t, path, mode.transpile)
					if result.exitCode != 1 || result.stdout != "" || !strings.Contains(result.stderr, test.diagnostic) || !strings.Contains(result.stderr, "invalid.lyn:") {
						t.Fatalf("exit=%d stdout=%q stderr=%q; expected a source diagnostic containing %q", result.exitCode, result.stdout, result.stderr, test.diagnostic)
					}
				})
			}
		})
	}
}
