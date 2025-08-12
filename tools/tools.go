//go:build tools

// Package tools manages development tool dependencies.
// This file is used to track tool dependencies in go.mod without including them in the main binary.
// Tools are installed locally to tools/bin/ directory for reproducible builds.
package tools

// Import all Go-based development tools used in the build process
import (
	// Linting and code quality tools
	_ "github.com/golangci/golangci-lint/cmd/golangci-lint"
	_ "github.com/securego/gosec/v2/cmd/gosec"
	
	// Testing and coverage tools
	_ "github.com/orlangure/gocovsh"
	_ "github.com/msoap/go-carpet"
	
	// Build and formatting tools
	_ "github.com/bazelbuild/buildtools/buildifier"
)