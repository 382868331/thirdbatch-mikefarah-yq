package cmd

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixYq013SourceContract(t *testing.T) {
    source, err := os.ReadFile("utils.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if outputFormatType == yqlib.YamlFormat ||") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if outputFormatType != yqlib.YamlFormat ||") {
        t.Fatalf("mutated source contract is still present")
    }
}
