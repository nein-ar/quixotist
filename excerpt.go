package quixotist

import (
	htmltmpl "html/template"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// a preview takes whole blocks until it has this many words
const excerptWords = 70

// excerpt is the start of a page as it is written, headings and the elements
// around sections aside
func excerpt(content string) (htmltmpl.HTML, error) {
	body := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := html.ParseFragment(strings.NewReader(content), body)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	words := 0
	var take func([]*html.Node) error
	take = func(nodes []*html.Node) error {
		for _, n := range nodes {
			if words >= excerptWords {
				return nil
			}
			if n.DataAtom == atom.Section {
				var inner []*html.Node
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					inner = append(inner, c)
				}
				if err := take(inner); err != nil {
					return err
				}
				continue
			}
			start := b.Len()
			if err := html.Render(&b, n); err != nil {
				return err
			}
			// markup counts, so a preview ends where it did under hugo
			words += len(strings.Fields(b.String()[start:]))
		}
		return nil
	}
	if err := take(nodes); err != nil {
		return "", err
	}
	return htmltmpl.HTML(b.String()), nil
}
