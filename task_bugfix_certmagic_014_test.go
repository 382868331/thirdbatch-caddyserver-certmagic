package certmagic

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixCertmagic014SourceContract(t *testing.T) {
    source, err := os.ReadFile("solvers.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "case <-time.After(m.PropagationDelay):") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "case <=-time.After(m.PropagationDelay):") {
        t.Fatalf("mutated source contract is still present")
    }
}
