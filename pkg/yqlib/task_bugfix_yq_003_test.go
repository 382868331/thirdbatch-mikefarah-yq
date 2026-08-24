package yqlib

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixYq003SourceContract(t *testing.T) {
    source, err := os.ReadFile("lib.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for index := 0; index < len(content)-1; index = index + 2 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for index := 0; index < len(content)+ 1; index = index + 2 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
