package yqlib

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixYq011SourceContract(t *testing.T) {
    source, err := os.ReadFile("operator_sort_keys.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "sortedContent[1+(index*2)] = valueBucket[keyString]") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "sortedContent[1+(index/ 2)] = valueBucket[keyString]") {
        t.Fatalf("mutated source contract is still present")
    }
}
