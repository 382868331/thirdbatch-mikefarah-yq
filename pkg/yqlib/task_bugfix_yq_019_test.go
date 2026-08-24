package yqlib

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixYq019SourceContract(t *testing.T) {
    source, err := os.ReadFile("printer_node_info.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if errorWriting != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if errorWriting == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
