package certmagic

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisCertmagic016SourceContract(t *testing.T) {
    source, err := os.ReadFile("account.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err == nil && bytes.Equal(bytes.TrimSpace(keyBytes), bytes.TrimSpace(privateKeyPEM)) {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if err == nil || bytes.Equal(bytes.TrimSpace(keyBytes), bytes.TrimSpace(privateKeyPEM)) {") {
        t.Fatalf("mutated source contract is still present")
    }
}
