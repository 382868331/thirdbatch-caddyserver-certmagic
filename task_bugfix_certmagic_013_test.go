package certmagic

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixCertmagic013SourceContract(t *testing.T) {
    source, err := os.ReadFile("ratelimiter.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "case <-ctx.Done():") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "case <=-ctx.Done():") {
        t.Fatalf("mutated source contract is still present")
    }
}
