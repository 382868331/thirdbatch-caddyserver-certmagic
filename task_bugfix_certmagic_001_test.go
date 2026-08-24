package certmagic

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixCertmagic001SourceContract(t *testing.T) {
    source, err := os.ReadFile("filestorage.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if !ok && err == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if !ok || err == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
