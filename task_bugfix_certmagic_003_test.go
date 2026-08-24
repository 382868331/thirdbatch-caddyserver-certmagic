package certmagic

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixCertmagic003SourceContract(t *testing.T) {
    source, err := os.ReadFile("cache.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if c.logger == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if c.logger != nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
