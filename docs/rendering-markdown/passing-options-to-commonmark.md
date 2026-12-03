---
title: Passing options to Commonmark
weight: 4
---

Under the hood, [Goldmark](https://github.com/yuin/goldmark) renders CommonMark.
PHP's `commonmark_options` arrays are replaced by typed Goldmark configuration:

```go
import (
    "github.com/yuin/goldmark"
    "github.com/yuin/goldmark/extension"
    "github.com/yuin/goldmark/renderer/html"
)

func renderGFM(ctx context.Context, source string) (string, error) {
    return markdown.ToHTML(ctx, source, func(o *markdown.Options) {
        o.ExtensionKey = "gfm-hard-wraps-v1"
        o.Configure = func(md goldmark.Markdown) {
            extension.GFM.Extend(md)
            md.Renderer().AddOptions(html.WithHardWraps())
        }
    })
}
```

Also import `context` and `github.com/spatie/laravel-markdown-go`.

`Configure` runs on a fresh parser and renderer for each document. It can install
extensions, parser options, inline parsers, AST transformers and block or inline
node renderers. Goldmark uses lower numeric priorities first. The built-in
heading and fenced-code renderer has priority 500, so use a lower value to
replace it. Default Goldmark HTML renderers have priority 1000.

Provide an `ExtensionKey` that includes every output-affecting setting and version
of your extension code. It is required when `Configure` is set, so shared caches
cannot accidentally mix different configurations. Extensions are trusted code
and must escape any generated HTML. Keep callbacks safe for concurrent use.
