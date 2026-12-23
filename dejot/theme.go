// Package quixotist is the look of the nein.ar sites, as a theme dejot builds with
package quixotist

import (
	"embed"
	"io/fs"
)

// all: keeps _default, which embed leaves out otherwise
//go:embed all:theme
var files embed.FS

// Name is what a site sets as its theme to get this one
const Name = "quixotist"

// Theme holds the layouts and the static files
func Theme() (fs.FS, error) {
	return fs.Sub(files, "theme")
}
