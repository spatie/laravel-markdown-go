---
title: Adding custom attributes
weight: 4
---

Attributes passed to the component's `Attrs` map are added to the wrapper div:

```html
{{template "markdown::markdown" (dict
    "Source" .Body
    "Attrs" (dict "class" "prose" "data-article" .ID)
)}}
```

Laravel Go's `merge` helper escapes attribute values. Pass attribute names and
values chosen by your application, not arbitrary attribute maps from users.
