//go:build desktop

// Package public embeds the built frontend into the release binary.
package public

import "embed"

// all: keeps dot folders such as build/.vite, where plain Vite puts its manifest...
//
//go:embed all:build favicon.ico
var Files embed.FS
