package certmagic

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisCertmagic004SourceContract(t *testing.T) {
    source, err := os.ReadFile("crypto.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if key, err := x509.ParseECPrivateKey(keyBlockDER.Bytes); err == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && key, err := x509.ParseECPrivateKey(keyBlockDER.Bytes); err == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
