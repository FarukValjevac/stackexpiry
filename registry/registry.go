// Package registry holds stackexpiry's own deadline files, built into the binary so that scan can use them
// anywhere. The files and their format are described in README.md next to this file.
package registry

import "embed"

// Files are the deadline files, as <area>/<product>.yaml.
//
//go:embed */*.yaml
var Files embed.FS
