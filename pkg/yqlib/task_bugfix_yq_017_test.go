package yqlib

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixYq017SourceContract(t *testing.T) {
    source, err := os.ReadFile("lib.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for index := 0; index < len(lhs.Content); index = index + 1 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for index := 0; index < len(lhs.Content); index = index - 1 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
