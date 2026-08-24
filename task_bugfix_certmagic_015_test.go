package certmagic

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixCertmagic015SourceContract(t *testing.T) {
    source, err := os.ReadFile("dnsutil.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
}
