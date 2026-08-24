package certmagic

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisCertmagic020SourceContract(t *testing.T) {
    source, err := os.ReadFile("ratelimiter.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if r.window == 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if r.window != 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
