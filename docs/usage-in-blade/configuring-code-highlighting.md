---
title: Configuring code highlighting
weight: 2
---

By default, Chroma highlights code blocks with the `github` style. Set
`MARKDOWN_THEME` or `cfg.Options.Theme` to choose the default theme.

If you want to change the theme for a particular component, create a service copy
in the handler and pass it as `Renderer`:

```go
renderer, err := markdown.From(r).With(func(o *markdown.Options) {
    o.Theme = styles.Get("github-dark")
})
```

Import `github.com/alecthomas/chroma/v2/styles` and check `err` before using the
copy. See [general usage](general-usage.md) for passing it to a component.

## Disabling code highlighting

Code highlighting can be disabled globally with `MARKDOWN_HIGHLIGHT_CODE=false`.
For a particular component, set `o.HighlightCode = false` in `With`.

See [configuring code highlighting](../rendering-markdown/configuring-code-highlighting.md)
for custom Chroma styles and simultaneous light and dark palettes. Shiki theme
files are not supported by this native Go renderer.
