// Command quixotist builds a static site from Djot with the quixotist theme
package main

import (
	"github.com/nein-ar/quixotist"

	"github.com/nein-ar/dejot/cli"
)

func main() {
	cli.Program{
		Name:   "quixotist",
		Usage:  "build a static site with the quixotist theme",
		Config: "config.toml",
		Setup:  quixotist.Setup,
	}.Main()
}
