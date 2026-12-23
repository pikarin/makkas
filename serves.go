package main

import (
	"slices"
	"strings"
)

// The options every command accepts, as go.laravel.com v0.5.0 declares them
// in globalFlags (command.go). Help is left out: it never serves.
var globalOptions = []string{"q", "quiet", "v", "vv", "vvv", "verbose", "n", "no-interaction"}

// serves reports whether the command line starts the server. It mirrors the
// framework's unexported commandName (command.go): the first argument that is
// not an option names the command, and a command line without one serves.
func serves(args []string) bool {
	if slices.ContainsFunc(args, isHelp) {
		return false
	}

	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			return arg == "serve"
		}
		name, _, _ := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		if !slices.Contains(globalOptions, name) {
			break
		}
	}

	return true
}

func isHelp(arg string) bool {
	return arg == "-h" || arg == "-help" || arg == "--help"
}
