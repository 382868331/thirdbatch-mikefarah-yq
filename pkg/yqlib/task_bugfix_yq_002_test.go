package yqlib

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixYq002SourceContract(t *testing.T) {
    source, err := os.ReadFile("operator_strings.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(allMatches) > 0 && len(allMatches[0]) == 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(allMatches) > 0 || len(allMatches[0]) == 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
