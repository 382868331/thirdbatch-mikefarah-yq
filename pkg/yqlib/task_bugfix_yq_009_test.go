package yqlib

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixYq009SourceContract(t *testing.T) {
    source, err := os.ReadFile("operator_sort.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "} else if lhsNum > rhsNum {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "} else if lhsNum >= rhsNum {") {
        t.Fatalf("mutated source contract is still present")
    }
}
