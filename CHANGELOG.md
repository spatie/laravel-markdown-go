# Changelog

All notable changes will be documented here.

## v0.1.3

- Require Laravel Go v0.2.0 and use its lazy named-cache selector.

## v0.1.2

- Add standalone `ToHTML(ctx, source, changes...)` with all renderer option callbacks.
- Keep reusable renderers, front matter access and Laravel service caching unchanged.
- Simplify standalone rendering examples.

## v0.1.1

- Reject cache seconds that overflow Go's duration range during registration.
- Use Goldmark's current text API for code annotations.
- Document staticcheck and the supported cache duration range.

## v0.1.0

- Port Markdown rendering, anchors, syntax highlighting, dual and custom themes, line annotations and YAML front matter.
- Add Laravel Go registration, native caching, a template function and wrapper component.
- Preserve custom renderer factories and Goldmark extension, parser and node renderer hooks.
- Adapt the PHP documentation hierarchy for Go and document differences from PHP.
