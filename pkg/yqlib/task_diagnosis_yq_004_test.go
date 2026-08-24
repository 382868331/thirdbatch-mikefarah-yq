package yqlib

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisYq004SourceContract(t *testing.T) {
    source, err := os.ReadFile("encoder_ini.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if node.Kind == MappingNode {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if node.Kind != MappingNode {") {
        t.Fatalf("mutated source contract is still present")
    }
}
