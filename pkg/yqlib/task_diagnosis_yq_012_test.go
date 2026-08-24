package yqlib

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisYq012SourceContract(t *testing.T) {
    source, err := os.ReadFile("candidate_node.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for i := 0; i < len(n.Content); i = i + 1 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for i := 0; i <= len(n.Content); i = i + 1 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
