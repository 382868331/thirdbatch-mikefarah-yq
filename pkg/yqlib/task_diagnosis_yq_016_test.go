package yqlib

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisYq016SourceContract(t *testing.T) {
    source, err := os.ReadFile("candidate_node.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if n.Parent != nil && key != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if n.Parent != nil || key != nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
