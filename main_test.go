package main

import (
	"bytes"
	"testing"
)

func TestGreeting(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		shout bool
		want  string
	}{
		{"default", "", false, "hello, world"},
		{"name", "Ada", false, "hello, Ada"},
		{"shout name", "Ada", true, "HELLO, ADA"},
		{"shout default", "", true, "HELLO, WORLD"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := greeting(tc.in, tc.shout); got != tc.want {
				t.Errorf("greeting(%q, %v) = %q, want %q", tc.in, tc.shout, got, tc.want)
			}
		})
	}
}

const wantUsage = `Usage: playground [flags]

  --name string    name to greet (default "world")
  --shout          print the greeting in uppercase
  --version        print the version and exit
  --help           show usage and exit
`

func TestRun(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "no flag", args: nil, want: "hello, world\n"},
		{name: "name flag", args: []string{"--name", "Ada"}, want: "hello, Ada\n"},
		{name: "empty name flag falls back to world", args: []string{"--name", ""}, want: "hello, world\n"},
		{name: "shout name flag", args: []string{"--name", "Ada", "--shout"}, want: "HELLO, ADA\n"},
		{name: "shout default", args: []string{"--shout"}, want: "HELLO, WORLD\n"},
		{name: "shout empty name falls back to world", args: []string{"--name", "", "--shout"}, want: "HELLO, WORLD\n"},
		{name: "upper name flag", args: []string{"--name", "Ada", "--upper"}, want: "HELLO, ADA\n"},
		{name: "upper default", args: []string{"--upper"}, want: "HELLO, WORLD\n"},
		{name: "upper empty name falls back to world", args: []string{"--name", "", "--upper"}, want: "HELLO, WORLD\n"},
		{name: "upper and shout together", args: []string{"--name", "Ada", "--upper", "--shout"}, want: "HELLO, ADA\n"},
		{name: "version flag", args: []string{"--version"}, want: "playground 0.1.0\n"},
		{name: "help flag", args: []string{"--help"}, want: wantUsage},
		{name: "-h flag", args: []string{"-h"}, want: wantUsage},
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

func TestRunVersionTakesPrecedence(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"--name", "Ada", "--version"}, &buf); err != nil {
		t.Fatalf("run(--name Ada --version) returned error: %v", err)
	}
	if buf.String() != "playground 0.1.0\n" {
		t.Errorf("run(--name Ada --version) = %q, want %q", buf.String(), "playground 0.1.0\n")
	}
}

func TestRunHelpTakesPrecedence(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"--name", "Ada", "--help"}, &buf); err != nil {
		t.Fatalf("run(--name Ada --help) returned error: %v", err)
	}
	if buf.String() != wantUsage {
		t.Errorf("run(--name Ada --help) = %q, want %q", buf.String(), wantUsage)
	}
}

func TestRunUnknownFlag(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"--bogus"}, &buf); err == nil {
		t.Errorf("run(--bogus) = nil error, want non-nil")
	}
}
