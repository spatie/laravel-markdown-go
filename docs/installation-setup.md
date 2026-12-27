---
title: Installation & setup
weight: 4
---

## Upgrading to v0.1.6

Upgrade Laravel Go to v0.7.0 with this package. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying.

You can install the package with Go modules:

```sh
go get github.com/spatie/laravel-markdown-go@v0.1.6
```

Add the package in `bootstrap/app.go`:

```go
package bootstrap

import (
	markdown "github.com/spatie/laravel-markdown-go"
	laravel "go.laravel.com"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{markdown.New()},
	}
}
```

To enable code highlighting, no extra executable or JavaScript package is needed.
Chroma is included in the compiled Go program.

There is no config file to publish. Pass a callback to change the defaults:

```go
markdown.New(func(cfg *markdown.Config) {
	cfg.Options.HighlightCode = true
	cfg.Options.RenderAnchors = true
	cfg.Options.RenderAnchorsAsLinks = false
	cfg.Options.CodeAnnotations = true
	cfg.Options.FrontMatter = false
	cfg.Options.UnsafeHTML = false
	cfg.CacheEnabled = true
	cfg.CacheStore = ""
	cfg.CacheDuration = time.Hour
})
```

Import `time` for duration values. `Options.Theme` defaults to Chroma's `github`
style and `DarkTheme` is absent. `Options.Configure` adds extensions, custom
renderers and inline parsers. `Config.RendererFactory` can replace the entire
rendering process. See [customizing the rendering process](advanced-usage/customizing-the-rendering-process.md).

These environment settings are read before your configuration callback:

| Variable | Default |
| --- | --- |
| `MARKDOWN_HIGHLIGHT_CODE` | `true` |
| `MARKDOWN_THEME` | `github` |
| `MARKDOWN_ANCHORS` | `true` |
| `MARKDOWN_ANCHOR_LINKS` | `false` |
| `MARKDOWN_CODE_ANNOTATIONS` | `true` |
| `MARKDOWN_FRONT_MATTER` | `false` |
| `MARKDOWN_CACHE_ENABLED` | `true` |
| `MARKDOWN_CACHE_STORE` | empty, the application's default |
| `MARKDOWN_CACHE_SECONDS` | `3600` |

Use a Chroma theme name for `MARKDOWN_THEME` and a nonnegative number of seconds
for `MARKDOWN_CACHE_SECONDS`.
