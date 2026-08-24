package yqlib

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixYq006SourceContract(t *testing.T) {
    source, err := os.ReadFile("encoder_json.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if node.Kind == ScalarNode && je.prefs.UnwrapScalar {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if node.Kind != ScalarNode && je.prefs.UnwrapScalar {") {
        t.Fatalf("mutated source contract is still present")
    }
}
