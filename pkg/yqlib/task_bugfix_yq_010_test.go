package yqlib

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixYq010SourceContract(t *testing.T) {
    source, err := os.ReadFile("encoder_toml.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if _, err := w.Write([]byte(\"\\n\")); err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if _, err := w.Write([]byte(\"\\n\")); err == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
