// Command storygrapher is the Go port of storygrapher/cli.py: a small,
// deterministic companion to inGitDB for story-specific queries and checks.
package main

import (
	"os"

	"github.com/sneat-co/storygrapher/internal/cli"
)

func main() {
	os.Exit(cli.Execute(os.Args[1:], os.Stdout, os.Stderr))
}
