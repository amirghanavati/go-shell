package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunREPL(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"multiple lines", "pear\napple\n", "$ $ $ "},
		{"blank lines", "\n  \n", "$ $ $ "},
		{"empty input", "", "$ "},
		{"final line without newline", "pear", "$ "},
		{"input with whitespace", "  pear  \n", "$ $ "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			if err := runREPL(strings.NewReader(tt.input), &output); err != nil {
				t.Fatal(err)
			}
			if got := output.String(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
