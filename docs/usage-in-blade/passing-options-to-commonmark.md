---
title: Passing options to Commonmark
weight: 8
---

Under the hood, Goldmark renders CommonMark. To pass options for a particular
component, configure a copy in the handler:

```go
renderer, err := markdown.From(r).With(func(o *markdown.Options) {
    o.ExtensionKey = "gfm-v1"
    o.Configure = func(md goldmark.Markdown) {
        extension.GFM.Extend(md)
    }
})
```

Import `github.com/yuin/goldmark` and `github.com/yuin/goldmark/extension`.
Check the error and pass the copy as `Renderer`, as shown in
[general usage](general-usage.md).

See [passing options to Commonmark](../rendering-markdown/passing-options-to-commonmark.md)
for extension identities, custom node renderers and parser priorities. PHP's
option-array keys do not apply to Goldmark.
