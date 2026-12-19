package main

import "testing"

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
