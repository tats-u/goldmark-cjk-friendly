# goldmark-cjk-friendly

[![https://pkg.go.dev/github.com/tats-u/goldmark-cjk-friendly/v3](https://pkg.go.dev/badge/github.com/tats-u/goldmark-cjk-friendly/v3.svg)](https://pkg.go.dev/github.com/tats-u/goldmark-cjk-friendly/v3)
[![https://goreportcard.com/report/github.com/tats-u/goldmark-cjk-friendly/v3](https://goreportcard.com/badge/github.com/tats-u/goldmark-cjk-friendly/v3)](https://goreportcard.com/report/github.com/tats-u/goldmark-cjk-friendly/v3)
[![Release](https://img.shields.io/github/release/tats-u/goldmark-cjk-friendly.svg)](https://github.com/tats-u/goldmark-cjk-friendly/releases)

This is a port of [`remark-cjk-friendly` / `markdown-it-cjk-friendly`](https://github.com/tats-u/markdown-cjk-friendly) for [goldmark](https://github.com/yuin/goldmark) as an external extension.

## Usage

v3 requires Go 1.25 or later and goldmark v2. For goldmark v1, use [goldmark-cjk-friendly/v2](https://pkg.go.dev/github.com/tats-u/goldmark-cjk-friendly/v2).

```sh
go get github.com/tats-u/goldmark-cjk-friendly/v3
```

This example enables GitHub Flavored Markdown (GFM) with CJK-friendly emphasis and strikethrough.

```go
package main

import (
    "os"

    "github.com/tats-u/goldmark-cjk-friendly/v3"
    "github.com/yuin/goldmark/v2/extension"
    "github.com/yuin/goldmark/v2/parser"
    "github.com/yuin/goldmark/v2/renderer/html"
)

func main() {
    p := parser.New(parser.WithExtensions(
        extension.NewGFMParser(), // Remove this line if you don't need GFM.
        cjkfriendly.NewEmphasisParser(),
        cjkfriendly.NewStrikethroughParser(), // Remove if you only need CJK-friendly emphasis.
    ))
    r := html.New(html.WithExtensions(
        // Without GFM, omit the next line or use extension.NewStrikethroughHTMLRenderer()
        // to keep strikethrough.
        extension.NewGFMHTMLRenderer(),
    ))

    source := []byte("あ**()**い~~()~~う")
    if err := r.Render(os.Stdout, source, p.Parse(source)); err != nil {
        panic(err)
    }
    // Output: <p>あ<strong>()</strong>い<del>()</del>う</p>
}
```

If you omit both GFM and strikethrough, use `html.New()` and remove the `extension` import.
With GFM enabled, omitting `cjkfriendly.NewStrikethroughParser()` keeps goldmark's standard strikethrough rules.

## Migrating from v2

Change the module import suffix from `/v2` to `/v3` and add `/v2` to goldmark's import path.
goldmark v2 configures parsers and renderers separately. Create new extensions for each parser and renderer.

| v2 extension | v3 arguments to `parser.WithExtensions` | HTML renderer |
| --- | --- | --- |
| `CJKFriendlyEmphasis` | `cjkfriendly.NewEmphasisParser()` | `html.New()` |
| `CJKFriendlyStrikethrough` | `cjkfriendly.NewStrikethroughParser()` | `html.New(html.WithExtensions(extension.NewStrikethroughHTMLRenderer()))` |
| `CJKFriendlyEmphasisAndStrikethrough` | Both constructors | Same as strikethrough |

If you used the low-level `NewCJKFriendlyEmphasisParser` or `NewCJKFriendlyStrikethroughParser`, the new constructors handle inline parser registration and priority for you.

## Escaped spaces

This extension recognizes `あ**()**あ` and preserves CommonMark behavior for `a**()**a`.
To emphasize punctuation between Latin letters, enable goldmark's escaped spaces and write `a\ **()**\ a`.

```go
p := parser.New(
    parser.WithEscapedSpace(),
    parser.WithExtensions(
        extension.NewGFMParser(), // Remove this line if you don't need GFM.
        cjkfriendly.NewEmphasisParser(),
        cjkfriendly.NewStrikethroughParser(), // Remove if you only need CJK-friendly emphasis.
    ),
)
r := html.New(html.WithExtensions(
    // Without GFM, omit the next line or use extension.NewStrikethroughHTMLRenderer()
    // to keep strikethrough.
    extension.NewGFMHTMLRenderer(),
))
```

## License

MIT (same as goldmark)
