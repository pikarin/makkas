package main

import "testing"

func TestServes(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{"no arguments", nil, true},
		{"serve", []string{"serve"}, true},
		{"serve with its options", []string{"serve", "--port", "9000"}, true},
		{"only serve options", []string{"--port", "9000"}, true},
		{"option with its value attached", []string{"--host=127.0.0.1"}, true},
		{"global option alone", []string{"-q"}, true},
		{"global option before serve", []string{"-vv", "serve"}, true},
		{"another command", []string{"version"}, false},
		{"namespaced command", []string{"migrate:status"}, false},
		{"global option before another command", []string{"--quiet", "migrate:status"}, false},
		{"help", []string{"--help"}, false},
		{"short help", []string{"-h"}, false},
		{"help for serve", []string{"serve", "--help"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := serves(tt.args); got != tt.want {
				t.Errorf("serves(%q) = %v, want %v", tt.args, got, tt.want)
			}
		})
	}
}
