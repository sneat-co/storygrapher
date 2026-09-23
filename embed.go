// Package storygrapher is a small, deterministic companion to inGitDB for
// story-specific queries and checks. This file only carries the embedded
// starter template, used by the profile-drift check (see
// internal/storygraph/profile.go) to compare a story's own collection
// definitions against the template's.
package storygrapher

import "embed"

// TemplateFS embeds the starter story template shipped at templates/story,
// including every collection's .collection/definition.yaml. go:embed cannot
// reach outside its own package directory, so this embed lives at the module
// root (where templates/story is) and internal packages import it from here.
//
//go:embed all:templates/story
var TemplateFS embed.FS
