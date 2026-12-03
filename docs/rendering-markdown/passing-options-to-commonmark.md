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

You can use `Configure` to add Goldmark extensions, parser options and custom
renderers. An `ExtensionKey` is required so cached results stay separate when
your configuration changes. Change the key when you change your extension code.

Raw HTML is omitted by default. Set `UnsafeHTML` to `true` only for trusted content.
Custom extensions must escape the HTML they generate.
