---
title: Rendering anchors
weight: 3
---

By default, the component adds anchors to all headings. To disable this behaviour
globally, set `MARKDOWN_ANCHORS=false` or `cfg.Options.RenderAnchors = false`.

If you don't want to render anchors for a particular component, create a copy:

```go
func rendererWithoutAnchors(ctx context.Context) (*markdown.Service, error) {
	return markdown.From(ctx).With(func(o *markdown.Options) {
		o.RenderAnchors = false
	})
}
```

Import `context` and `github.com/spatie/laravel-markdown-go`.
Pass the copy as `Renderer`, as shown in
[general usage](general-usage.md). Set `o.RenderAnchorsAsLinks = true` to add
permalinks instead. They require `RenderAnchors = true`.
