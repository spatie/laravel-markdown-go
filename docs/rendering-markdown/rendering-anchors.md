---
title: Rendering anchors
weight: 3
---

By default, the renderer adds anchors to all headings in the rendered HTML. To
disable this behaviour, set `MARKDOWN_ANCHORS=false` or configure it in code:

```go
func renderWithoutAnchors(ctx context.Context, source string) (string, error) {
	return markdown.ToHTML(ctx, source, func(o *markdown.Options) {
		o.RenderAnchors = false
	})
}
```

Import `context` and `github.com/spatie/laravel-markdown-go`.

Set `RenderAnchorsAsLinks = true` to add a permalink inside each heading:

```html
<h1 id="my-title">My title <a class="heading-anchor" href="#my-title" aria-label="Link to this section">#</a></h1>
```

Repeated headings get unique IDs such as `my-title-2`. Unlike PHP, the permalink
sits inside the heading rather than wrapping it, so headings can contain links.
