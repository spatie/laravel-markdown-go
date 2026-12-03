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

IDs use visible heading text and transliterate accented characters. Repeated
headings get unique IDs such as `my-title-2`. Empty slugs use `section`. The
uniqueness state resets for each document. Disabling anchors also disables
permalinks. This port does not wrap entire headings in an anchor, so a heading
containing a link does not create nested links.
