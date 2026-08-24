package yqlib

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisYq020SourceContract(t *testing.T) {
    source, err := os.ReadFile("encoder_xml.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for i := 0; i < len(node.Content); i += 2 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for i := 0; i <= len(node.Content); i += 2 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
