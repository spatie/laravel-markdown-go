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

Unlike PHP's forever cache, the default is one hour because Laravel Go's cache
requires a finite lifetime. `markdown.ToHTML` and `NewRenderer` do not use the
application cache.
