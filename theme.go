// Package quixotist is a theme for ssg and what the theme needs of the program
package quixotist

import (
	"embed"
	"html"
	htmltmpl "html/template"
	"io"
	"io/fs"
	"strings"

	"github.com/nein-ar/dejot/ssg"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/kyokomi/emoji/v2"
)

// all: keeps _default, _markup and _use, which embed leaves out otherwise
//
//go:embed all:theme
var files embed.FS

// Name is what a site sets as its theme to get this one
const Name = "quixotist"

const (
	codeStyle = "monokai"
	tabWidth  = 4
	codeAttrs = ` tabindex="0"`
)

// Setup gives a configuration the theme and the functions its templates call
func Setup(cfg *ssg.Config) error {
	theme, err := fs.Sub(files, "theme")
	if err != nil {
		return err
	}
	if cfg.Themes == nil {
		cfg.Themes = make(map[string]fs.FS)
	}
	cfg.Themes[Name] = theme
	if cfg.Theme == "" {
		cfg.Theme = Name
	}
	if cfg.Funcs == nil {
		cfg.Funcs = make(htmltmpl.FuncMap)
	}
	cfg.Funcs["highlight"] = highlight
	cfg.Funcs["excerpt"] = excerpt
	cfg.Symbol = symbol
	return nil
}

func symbol(name string) (string, bool) {
	s, ok := emoji.CodeMap()[":"+name+":"]
	return s, ok
}

// preWrapper writes the elements around highlighted code
type preWrapper struct{ lang string }

func (w preWrapper) Start(_ bool, styleAttr string) string {
	lang := html.EscapeString(w.lang)
	return `<pre` + codeAttrs + styleAttr + `><code class="language-` + lang + `" data-lang="` + lang + `">`
}

func (preWrapper) End(bool) string { return `</code></pre>` }

// highlight renders a code block, coloured when its language is known
func highlight(code, lang string) (htmltmpl.HTML, error) {
	lexer := lexers.Get(lang)
	if lang == "" || lexer == nil {
		return htmltmpl.HTML(`<pre` + codeAttrs + `><code>` + html.EscapeString(code) + `</code></pre>`), nil
	}
	tokens, err := chroma.Coalesce(lexer).Tokenise(nil, code)
	if err != nil {
		return "", err
	}
	f := chromahtml.New(chromahtml.TabWidth(tabWidth), chromahtml.WithPreWrapper(preWrapper{lang}))
	var b strings.Builder
	io.WriteString(&b, `<div class="highlight">`)
	if err := f.Format(&b, styles.Get(codeStyle), tokens); err != nil {
		return "", err
	}
	io.WriteString(&b, `</div>`)
	return htmltmpl.HTML(b.String()), nil
}
