package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRootCmd_HelpAndCompletion(t *testing.T) {
	cmd := newRootCmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"--help"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("help failed: %v", err)
	}
	out := buf.String()
	for _, sub := range []string{"get", "search", "browse", "inspect", "datastore", "stats", "health", "completion"} {
		if !strings.Contains(out, sub) {
			t.Errorf("help output missing subcommand %q", sub)
		}
	}
}

func TestRootCmd_InvalidFormat(t *testing.T) {
	cmd := newRootCmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"health", "--format", "xml"})

	if err := cmd.Execute(); err == nil {
		t.Fatal("expected error for invalid format xml")
	}
}
