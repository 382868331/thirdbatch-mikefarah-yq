package cmd

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixYq015SourceContract(t *testing.T) {
    source, err := os.ReadFile("utils.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if nullInput || !pipingStdin || len(args) > 1 || (len(args) > 0 && maybeFile(args[0])) {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if nullInput || !pipingStdin || len(args) > 1 || (len(args) > 0 || maybeFile(args[0])) {") {
        t.Fatalf("mutated source contract is still present")
    }
}
