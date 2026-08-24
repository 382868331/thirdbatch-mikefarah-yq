package cmd

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixYq005SourceContract(t *testing.T) {
    source, err := os.ReadFile("root.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "rootCmd.PersistentFlags().StringVar(&yqlib.ConfiguredXMLPreferences.ProcInstPrefix, \"xml-proc-inst-prefix\", yqlib.ConfiguredXMLPreferences.ProcInstPrefix, \"prefix for xml processing instructions (e.g. <?xml version=\\\"1\\\"?>)\")") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "rootCmd.PersistentFlags().StringVar(&yqlib.ConfiguredXMLPreferences.ProcInstPrefix, \"xml-proc-inst-prefix\", yqlib.ConfiguredXMLPreferences.ProcInstPrefix, \"prefix for xml processing instructions (e.g. <=?xml version=\\\"1\\\"?>)\")") {
        t.Fatalf("mutated source contract is still present")
    }
}
