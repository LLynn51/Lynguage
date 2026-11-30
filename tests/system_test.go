package golden_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestSystemFunctionTypeErrors(t *testing.T) {
	assertRejectedPrograms(t, []rejectedProgram{
		{"clock arity", `clock_ns(1)`, "expects 0 arguments"},
		{"random bound type", `rand_int(true)`, "expected int"},
		{"file path type", `read_file(1)`, "expected str"},
		{"file data type", `write_file("out.txt",1)`, "expected str"},
	})
}

func TestFileEncodingErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.txt")
	if err := os.WriteFile(path, []byte{0xff, 0xfe}, 0600); err != nil {
		t.Fatal(err)
	}
	source := fmt.Sprintf("let result = read_file(%q)\nprintln(result.is_err(), ends_with(result.unwrap_err(), \"contains invalid UTF-8\"))\n", path)
	script := filepath.Join(t.TempDir(), "encoding.lyn")
	if err := os.WriteFile(script, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []struct {
		name      string
		transpile bool
	}{{"vm", false}, {"transpile", true}} {
		t.Run(mode.name, func(t *testing.T) {
			result := runCLI(t, script, mode.transpile)
			if result.exitCode != 0 || result.stderr != "" || result.stdout != "true true\n" {
				t.Fatalf("exit=%d stdout=%q stderr=%q", result.exitCode, result.stdout, result.stderr)
			}
		})
	}
}
