package transpiler_test

import (
	"bytes"
	"context"
	"errors"
	"lynguage/internal/transpiler"
	"lynguage/internal/vm"
	"os/exec"
	"strings"
	"testing"
)

func TestCollectionRuntimeDiagnostics(t *testing.T) {
	for name, source := range map[string]string{
		"callback":       "def broken(value: int) -> int { return value / 0 }\nmap(append(make_slice<int>(0,0), 1), broken)",
		"nil reference":  "make_slice<Map<int,int>>(1,1)[0].set(1,2)",
		"invalid bitset": "make_bitset(2).test(2)",
	} {
		t.Run(name, func(t *testing.T) {
			goSource, program := compileBoth(t, source)
			var vmOutput, nativeOutput, nativeErrors bytes.Buffer
			vmError := vm.Run(program, &vmOutput)
			if vmError == nil {
				t.Fatal("expected VM error")
			}
			err := transpiler.Run(context.Background(), goSource, nil, &nativeOutput, &nativeErrors)
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 || nativeErrors.String() != vmError.Error()+"\n" {
				t.Fatalf("native=%v %q; VM=%v", err, nativeErrors.String(), vmError)
			}
			if name == "callback" && !strings.HasPrefix(vmError.Error(), "1:") {
				t.Fatalf("lost callback source location: %v", vmError)
			}
		})
	}
}
