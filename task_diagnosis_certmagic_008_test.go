package certmagic

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisCertmagic008SourceContract(t *testing.T) {
    source, err := os.ReadFile("config.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if attempt < len(retryIntervals) && attempt >= 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if attempt <= len(retryIntervals) && attempt >= 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
