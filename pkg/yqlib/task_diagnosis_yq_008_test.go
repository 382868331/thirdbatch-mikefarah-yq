package yqlib

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisYq008SourceContract(t *testing.T) {
    source, err := os.ReadFile("write_in_place_handler.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && err != nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
