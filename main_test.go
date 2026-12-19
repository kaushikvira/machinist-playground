package main

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "no flag", args: nil, want: "hello, world\n"},
		{name: "name flag", args: []string{"--name", "Ada"}, want: "hello, Ada\n"},
		{name: "empty name flag falls back to world", args: []string{"--name", ""}, want: "hello, world\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := run(tt.args, &buf); err != nil {
				t.Fatalf("run(%v) returned error: %v", tt.args, err)
			}
			if buf.String() != tt.want {
				t.Errorf("run(%v) = %q, want %q", tt.args, buf.String(), tt.want)
			}
		})
	}
}

func TestRunUnknownFlag(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"--bogus"}, &buf); err == nil {
		t.Errorf("run(--bogus) = nil error, want non-nil")
	}
}
