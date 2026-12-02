---
title: Customizing the rendering process
weight: 8
---

The markdown given to the component and service is converted by the renderer
returned by `Config.RendererFactory`. This replaces PHP's `renderer_class`.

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
include its version and every setting that affects the output. The factory is
used by direct service calls, templates, wrapper components and `Service.With`
overrides. Replacements must be safe for concurrent use and must honor context
cancellation for I/O. Generated HTML is trusted, so escape untrusted data yourself.

Go uses composition rather than class inheritance. You can embed or delegate to
`*markdown.MarkdownRenderer` inside your implementation. Register the factory
through `Config`, not by registering a duplicate service, since Laravel Go
v0.1.0 resolves the first matching service type.
