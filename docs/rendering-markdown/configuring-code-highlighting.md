---
title: Configuring code highlighting
weight: 2
---

By default, [Chroma](https://github.com/alecthomas/chroma) highlights code blocks.
Use a language name after the opening fence, such as `go`, `php`, `js` or `bash`.
Unknown languages fall back to escaped plain text. Chroma's language coverage and
token colors are not identical to Shiki's.

## Configuring a theme

Set `MARKDOWN_THEME=github-dark`, or assign a Chroma style in your configuration.
The default style is `github`. See [Chroma's styles](https://github.com/alecthomas/chroma/tree/master/styles)
for available names:

```go
import "github.com/alecthomas/chroma/v2/styles"

func renderDark(ctx context.Context, source string) (string, error) {
    return markdown.ToHTML(ctx, source, func(o *markdown.Options) {
        o.Theme = styles.Get("github-dark")
    })
}
```

Also import `context` and `github.com/spatie/laravel-markdown-go`.

Chroma's `styles.Get` falls back for unknown names. Use `styles.Registry[name]`
when you want to reject an unknown name, as the package does for `MARKDOWN_THEME`.

For a custom theme, load a Chroma XML style with `chroma.NewXMLStyle(reader)` or
build a `*chroma.Style` with `chroma.NewStyle`. Pass the resulting style as `Theme`.
This replaces PHP's path to a VSCode theme. Theme contents are included in cache
identity, so replacing a theme does not reuse stale output. Do not mutate styles
after constructing a renderer.

## Light and dark themes

Set both palettes to emit CSS variables for each token:

```go
func renderDualTheme(ctx context.Context, source string) (string, error) {
    return markdown.ToHTML(ctx, source, func(o *markdown.Options) {
        o.Theme = styles.Get("github")
        o.DarkTheme = styles.Get("github-dark")
    })
}
```

The output uses the light palette until your site's CSS selects the dark values:

```css
.dark .chroma, .dark .chroma span {
    color: var(--markdown-color-dark) !important;
}
.dark .chroma {
    background-color: var(--markdown-background-color-dark) !important;
}
```

The package does not install a theme switcher or global stylesheet.

## Disabling code highlighting

Code highlighting can be disabled globally by setting
`MARKDOWN_HIGHLIGHT_CODE=false` or `cfg.Options.HighlightCode = false`.
For an individual renderer:

```go
func renderWithoutHighlighting(ctx context.Context, source string) (string, error) {
    return markdown.ToHTML(ctx, source, func(o *markdown.Options) {
        o.HighlightCode = false
    })
}
```

Disabled highlighting preserves literal code, including `+ ` and `- ` markers,
and still escapes HTML. It also disables line annotations.
