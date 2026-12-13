// Package content contains the reviewed and draft source material.
package content

import "embed"

//go:embed *.md catalog.json
var Files embed.FS
