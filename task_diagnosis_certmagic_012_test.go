package certmagic

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisCertmagic012SourceContract(t *testing.T) {
    source, err := os.ReadFile("handshake.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if cfg.DefaultServerName != \"\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if cfg.DefaultServerName == \"\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
