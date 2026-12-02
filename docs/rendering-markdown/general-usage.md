---
title: General usage
weight: 1
---

You can render any markdown by resolving the service from the context and calling
`ToHTML`. All options of the package configuration will be used:

```go
html, err := markdown.From(r).ToHTML(r, source)
if err != nil {
    return web.Fail(err)
}
```

In a handler, `r` is `*web.Request`. In a job, listener or command, pass its `ctx`
instead. Use the returned HTML only after checking the error.

For a renderer without application integration or caching:

```go
renderer, err := markdown.NewRenderer()
if err != nil {
    return err
}
html, err := renderer.ToHTML(ctx, source)
```

## Front matter

Enable `Options.FrontMatter` to parse an opening YAML header. `ConvertToHTML`
returns both the HTML and metadata, bypassing the HTML cache:

```go
renderer, err := markdown.NewRenderer(func(o *markdown.Options) {
    o.FrontMatter = true
})
if err != nil {
    return err
}
content, err := renderer.ConvertToHTML(ctx, "---\ntitle: My title\n---\n# My title")
if err != nil {
    return err
}
title := content.FrontMatter["title"]
html := content.HTML
```

Headers support YAML mappings, nested values and CRLF line endings. Invalid YAML
returns an error. An unclosed header remains ordinary Markdown. Metadata is data,
not an instruction to execute a template or load a file.
