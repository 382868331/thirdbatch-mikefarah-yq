package yqlib

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixYq018SourceContract(t *testing.T) {
    source, err := os.ReadFile("expression_postfix.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for len(opStack) > 0 && opStack[len(opStack)-1].TokenType != opener {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for len(opStack) > 0 || opStack[len(opStack)-1].TokenType != opener {") {
        t.Fatalf("mutated source contract is still present")
    }
}
