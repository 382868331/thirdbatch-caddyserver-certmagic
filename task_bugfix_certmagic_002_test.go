package certmagic

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixCertmagic002SourceContract(t *testing.T) {
    source, err := os.ReadFile("certificates.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return hostport[1 : len(hostport)-1]") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return hostport[1 : len(hostport)+ 1]") {
        t.Fatalf("mutated source contract is still present")
    }
}
