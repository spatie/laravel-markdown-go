---
title: Caching results
weight: 2
---

Code highlighting is a resource intensive process. That's why the component
ships with caching out of the box. By default, it uses the application's default
cache store.

To configure the store or disable caching, change the package configuration:

```go
markdown.New(func(cfg *markdown.Config) {
    cfg.CacheStore = "redis"
    cfg.CacheDuration = 30 * time.Minute
})
```

Use `CacheEnabled = false` or `CacheDuration = 0` to bypass both cache reads and
writes. Environment equivalents are `MARKDOWN_CACHE_ENABLED`,
`MARKDOWN_CACHE_STORE` and `MARKDOWN_CACHE_SECONDS`.

`MARKDOWN_CACHE_SECONDS` accepts whole seconds from `0` through `9223372036`
on 64-bit platforms. Values outside Go's `time.Duration` range stop startup
instead of wrapping to a different cache lifetime. Negative durations supplied
through `Config` also stop startup.

Unlike PHP's forever cache, the default is one hour because Laravel Go's cache
requires a finite lifetime. Cache backends, connections, tables and prefixes are
owned by the host application. The package does not register an implicit store.
Unknown store names follow Laravel Go's native startup or resolution errors.

The template function, wrapper component and service's `ToHTML` share the same
policy. `NewRenderer` is uncached. `ConvertToHTML` bypasses the HTML cache so it
can retain front matter.

Cache keys include the Markdown and every output-affecting renderer option,
including highlight mode, anchor links, extension identity and custom theme
contents. TTL and store selection do not change rendered content. When writing
a replacement renderer, include its configuration and version in `CacheKey`.
Errors are returned rather than stored as successful HTML.
