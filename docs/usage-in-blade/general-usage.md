---
title: General usage
weight: 1
---

Use the `markdown::markdown` component to render markdown to HTML:

```html
{{template "markdown::markdown" (dict "Source" .Body)}}
```

With `# My title` as the body, this produces:

```html
<div><h1 id="my-title">My title</h1>
</div>
```

The component uses all options of the package configuration. Do not mark the
input as `template.HTML`. The package returns the rendered HTML as template-safe
markup only after processing the Markdown. Source HTML is omitted by default.

## The template function

Alternatively, use the `markdown` function without a wrapper div:

```html
{{markdown .Body}}
{{markdown "[link to our website](https://spatie.be)"}}
```

This replaces PHP's `@markdown` directive. Go templates do not support Blade's
block directive or `x-markdown` syntax. Pass Markdown as data. It is never
executed as a template program.

## Per-component options

Create a copy in your handler and pass it as `Renderer`. The copy keeps the
configured renderer factory and cache policy, without changing other components:

```go
func showArticle(r *web.Request, source string) *web.Response {
	renderer, err := markdown.From(r).With(func(o *markdown.Options) {
		o.RenderAnchors = false
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.View("articles.show", map[string]any{
		"Body":     source,
		"Renderer": renderer,
	})
}
```

```html
{{template "markdown::markdown" (dict "Source" .Body "Renderer" .Renderer)}}
{{markdown .Body .Renderer}}
```

Application views may override the wrapper at
`resources/views/vendor/markdown/markdown.html`, using Laravel Go's native
package view override mechanism.
