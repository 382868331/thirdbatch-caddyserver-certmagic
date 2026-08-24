package certmagic

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixCertmagic011SourceContract(t *testing.T) {
    source, err := os.ReadFile("account.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if leEmail == \"\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if leEmail != \"\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
