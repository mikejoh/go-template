// Package buildinfo holds version metadata injected at build time via
// -ldflags (see the Makefile and .goreleaser.yaml).
package buildinfo

var (
	Version = "dev"
	Name    = "go-template"
	GitSHA  = "none"
)
