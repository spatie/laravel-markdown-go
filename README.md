# A highly configurable Markdown renderer for Laravel Go

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-markdown-go?style=flat-square)](https://github.com/spatie/laravel-markdown-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-markdown-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-markdown-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-markdown-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-markdown-go)

This package contains:

- a template function and component that can render markdown
- a highly configurable renderer that you can use to render markdown

Let's start with the provided `markdown` template function:

```html
{{markdown .Body}}
```

With `# My title` as the body, this produces:

```html
<h1 id="my-title">My title</h1>
```

You can also programmatically render HTML:

```go
func render(ctx context.Context, source string) (string, error) {
	return markdown.From(ctx).ToHTML(ctx, source)
}
```

Out of the box, the component and renderer can highlight code blocks with
[Chroma](https://github.com/alecthomas/chroma), add anchor links to headings,
and cache results using Laravel Go's native cache.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-markdown-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-markdown-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Documentation

You can find installation instructions and detailed usage at
[the dedicated documentation site](https://spatie.be/docs/laravel-markdown-go/v1/introduction).
The same documentation is in [`docs/`](docs/introduction.md).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`:

```sh
go get github.com/spatie/laravel-markdown-go@v0.1.2
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    "github.com/spatie/laravel-markdown-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{ markdown.New() },
    }
}
```

## Usage

```go
func renderTitle(ctx context.Context) (string, error) {
	return markdown.From(ctx).ToHTML(ctx, "# My title")
}
```

Pass a Laravel request, job or listener context as `ctx`. Import `context` and
`github.com/spatie/laravel-markdown-go`. For a renderer without an application or cache:

```go
func renderStandalone(ctx context.Context, source string) (string, error) {
	return markdown.ToHTML(ctx, source, func(o *markdown.Options) {
		o.RenderAnchorsAsLinks = true
	})
}
```

`ToHTML` accepts the same option callbacks as `NewRenderer`. Keep `NewRenderer` for reusable renderers or `ConvertToHTML` when you need front matter. The shortcut does not resolve Laravel services or use the application cache.

Configuration callbacks passed to `New` run after environment defaults. Use
`Config.RendererFactory` to replace the renderer, `Options.Configure` for Goldmark
extensions and custom block or inline parsing, and `Service.With` for component overrides.

Unlike the PHP package, this port uses native Go highlighting with Chroma styles,
not Shiki or Node. It uses Go templates instead of Blade. Raw HTML and unsafe links
are omitted by default. Only enable `UnsafeHTML` for trusted authors.
Caching defaults to one hour because Laravel Go requires a finite lifetime.

## Related packages

For CommonMark without Laravel integration, see [Goldmark](https://github.com/yuin/goldmark).
For code highlighting without Markdown support, see [Chroma](https://github.com/alecthomas/chroma).
The original PHP package is [spatie/laravel-markdown](https://github.com/spatie/laravel-markdown).

## Testing

```sh
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-markdown-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
