---
title: Introduction
weight: 1
---

This package contains:

- a template function and component that can render markdown
- a highly configurable renderer that you can use to render markdown

Let's start with an example of the provided `markdown::markdown` component:

```html
{{template "markdown::markdown" (dict "Source" .Body)}}
```

With `# My title` as the body, this produces:

```html
<div><h1 id="my-title">My title</h1>
</div>
```

You can also programmatically render HTML. By resolving the service from the
request, all options of the package configuration will be used:

```go
func render(ctx context.Context, source string) (string, error) {
	return markdown.From(ctx).ToHTML(ctx, source)
}
```

Out of the box, the component and renderer can:

- highlight code blocks with [Chroma](https://github.com/alecthomas/chroma), without Node or Shiki
- add anchor links to headings
- cache results to increase performance

You can also render markdown without a Laravel application:

```go
func renderStandalone(ctx context.Context, source string) (string, error) {
	return markdown.ToHTML(ctx, source)
}
```

Laravel Go uses Go templates rather than Blade. The renderer uses Goldmark and
Chroma rather than league/commonmark and Shiki.
