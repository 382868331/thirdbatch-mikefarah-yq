package yqlib

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixYq007SourceContract(t *testing.T) {
    source, err := os.ReadFile("decoder_csv_object.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for err == nil && len(contentRow) > 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for err == nil && len(contentRow) >= 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
