---
title: Customizing the rendering process
weight: 8
---

The markdown given to the component and service is converted by a renderer.
You can change it by setting `Config.RendererFactory` in your configuration.

For most customization, keep the default renderer and use `Options.Configure`.
It receives a fresh Goldmark environment for each document:

```go
markdown.New(func(cfg *markdown.Config) {
	cfg.Options.ExtensionKey = "gfm-footnotes-v1"
	cfg.Options.Configure = func(md goldmark.Markdown) {
		extension.GFM.Extend(md)
		extension.Footnote.Extend(md)
	}
})
```

Import `github.com/yuin/goldmark` and `github.com/yuin/goldmark/extension`.
For custom block or inline renderers, use
`md.Renderer().AddOptions(renderer.WithNodeRenderers(util.Prioritized(custom, 100)))`.
For an inline parser, use
`md.Parser().AddOptions(parser.WithInlineParsers(util.Prioritized(custom, 100)))`.
These are Goldmark's native interfaces, not PHP class names. Lower priorities
run first. See [passing options](../rendering-markdown/passing-options-to-commonmark.md).

## Replacing the renderer

Implement this interface when you need to replace the whole process:

```go
type Renderer interface {
	ConvertToHTML(context.Context, string) (markdown.Content, error)
	CacheKey() string
}
```

Then configure the factory:

```go
markdown.New(func(cfg *markdown.Config) {
	cfg.RendererFactory = func(options markdown.Options) (markdown.Renderer, error) {
		return NewCustomRenderer(options)
	}
})
```

`NewCustomRenderer` is your application's constructor. Its `CacheKey` must
include its version and the settings that affect the output. You can use
`*markdown.MarkdownRenderer` inside your implementation rather than extending a
PHP class. Custom renderers must escape the HTML they generate.
