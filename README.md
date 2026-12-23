# quixotist

A theme of `nein.ar` and the command that builds a site with it, on
[dejot](https://github.com/nein-ar/dejot). Pages are Djot.

```sh
go run github.com/nein-ar/quixotist/cmd/quixotist@master build -c config.toml
go run github.com/nein-ar/quixotist/cmd/quixotist@master serve -c config.toml
go run github.com/nein-ar/quixotist/cmd/quixotist@master new -c config.toml posts/hello
```

A program that builds its site with `ssg` calls `quixotist.Setup` on its
configuration. A site changes the theme by having files of the same names in
`layouts/` or `static/`.

## Configuration

```toml
title = "Example"
base_url = "https://example.org/"
theme = "quixotist"
footnote_return = "↗"
taxonomies = ["tags", "categories"]
paginate = 10

[params]
subtitle = "systems"
avatar = "/img/favicon.png"
window_title = "CONTENT_HOSTING"   # or "title", for the title of the page
window_status = "path"             # or any text
copyright = "All rights reserved to the individual."
header_tags = [ { text = "PLAN 9" }, { text = "VLLC", style = "highlight" } ]
marquee = { text = "..." }

[[params.widgets.left]]            # also center and right
type = "menu"                      # menu, status, hero, buttons, links, flag
title = "DIRECTORY"
dynamic = true                     # the sections, in place of menus.main
```

Front matter: `tags`, `toc`, `status`, `section_name`, `previews`,
`showcase_sections`, `cover`, `cover_style` (`sleek` or `academic`),
`cover_print_only`, `subtitle`, `abstract`, `author`, `affiliation`,
`version`, `license`.

## In a page

| written | gives |
| --- | --- |
| a `mermaid` code block | a diagram |
| a `chart` code block, `{height="300px"}` above it | a Chart.js chart |
| `inlineJS`, `inlineCSS`, `inlineD3JS`, `inlineChartJS` code blocks | the block run by the page |
| `[text](url){.prev img="..." noiframe="true"}` | a link that shows where it leads |
| `$`math`` | MathJax |
| `:smile:` | an emoji |

The libraries behind these are copied only to a site that uses them.
`archetypes/default.djot` shows each one.

## Styles

`css/quixotist.css` is the whole look, with no build step. A button in the
`buttons` widget takes a `class` of `accent`, `grey`, `purple`, `red`,
`black`, `green`, `slate`, `cream`, `blue` or `dashed`. A quotation may be a
`note` or a `quote`. A site changes a rule in a stylesheet of its own, linked
from `layouts/partials/head.html`.

`getLatestStaticAssets.sh` fetches the libraries again.

ISC or Unlicense.
