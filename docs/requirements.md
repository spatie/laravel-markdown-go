---
title: Requirements
weight: 3
---

This package requires:

- Go 1.27 or newer
- Laravel Go `go.laravel.com v0.2.0` or newer for application integration

Highlighting runs inside the Go binary. There is no Node, npm or Shiki dependency.
The standalone renderer needs no Laravel application context. The cached service
needs a request, job, listener or command context from your application.
