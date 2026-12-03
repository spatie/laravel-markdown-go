---
title: General usage
weight: 1
---

You can render any markdown by resolving the service from the context and calling
`ToHTML`. All options of the package configuration will be used:

```go
func render(ctx context.Context, source string) (string, error) {
	return markdown.From(ctx).ToHTML(ctx, source)
}
```

Import `context` and `github.com/spatie/laravel-markdown-go`. Pass a Laravel
request, job, listener or command context as `ctx`.

For a renderer without application integration or caching:

```go
func renderStandalone(ctx context.Context, source string) (string, error) {
	return markdown.ToHTML(ctx, source)
}
```

`markdown.ToHTML` accepts the same `func(*markdown.Options)` callbacks as `NewRenderer`, including custom Goldmark extensions, themes and renderers. Use `NewRenderer` to reuse a configuration. The standalone shortcut does not resolve a Laravel service or use the application cache.

## Front matter

Enable `Options.FrontMatter` to parse an opening YAML header. `ConvertToHTML`
returns both the HTML and metadata, bypassing the HTML cache:

```go
func renderWithMetadata(ctx context.Context) (markdown.Content, error) {
	renderer, err := markdown.NewRenderer(func(o *markdown.Options) {
		o.FrontMatter = true
	})
	if err != nil {
		return markdown.Content{}, err
	}
	return renderer.ConvertToHTML(ctx, "---\ntitle: My title\n---\n# My title")
}
```

Read `content.FrontMatter["title"]` and `content.HTML` from the returned value after checking the error.

Headers support YAML mappings, nested values and CRLF line endings. Invalid YAML
returns an error. An unclosed header remains ordinary Markdown. Metadata is data,
not an instruction to execute a template or load a file.
