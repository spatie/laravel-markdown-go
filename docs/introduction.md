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

Start with [installation & setup](installation-setup.md), then read
[usage in templates](usage-in-blade/general-usage.md) or
[rendering markdown](rendering-markdown/general-usage.md).

## Differences from PHP

The docs keep the PHP package's page hierarchy. The `usage-in-blade` paths now
describe Go templates, since Laravel Go does not run Blade. Goldmark replaces
league/commonmark, so parser options and extension types use Goldmark's API.
Chroma uses its own theme names and XML styles rather than VSCode themes.

Raw HTML and unsafe URLs are omitted by default. `UnsafeHTML` opts into trusted
editorial HTML. Extensions and replacement renderers are trusted application code
and must escape their own output. Markdown is never executed as a template program.

Heading IDs are unique within each document. Permalinks sit inside headings rather
than wrapping a heading, which avoids nesting links around headings containing links.
Caching defaults to one hour rather than forever, since Laravel Go requires a
finite lifetime. See [caching results](advanced-usage/caching-results.md).
