package quixotist

import (
	"io/fs"
	"testing"
)

func TestThemeCarriesBase(t *testing.T) {
	theme, err := Theme()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"layouts/_default/baseof.html", "static/assets/themes.css", "theme.toml"} {
		if _, err := fs.Stat(theme, name); err != nil {
			t.Error(err)
		}
	}
}
