---
title: Highlighting lines
weight: 1
---

When starting a code block, you can mark lines as highlighted, added, deleted and
focused:

````md
```go{1,3-4}{2-3}
package main
+ var added = 1
- var removed = 2
var end = 4
```
````

The first braces select highlighted lines. The second select focused lines.
Ranges are one-based and inclusive. Empty braces leave that group empty.
Malformed or descending ranges return `ErrInvalidAnnotation`, which you can
check with `errors.Is`. Ranges are checked without expanding them in memory.

The output uses `line`, `highlight`, `focus`, `add` and `del` classes. A focused
block gets `has-focus` on its `pre` element. Your application supplies the CSS,
for example:

```css
.chroma .highlight { background: #fff2b3; }
.chroma .add { background: #dcfce7; }
.chroma .del { background: #fee2e2; }
.chroma.has-focus .line:not(.focus) { opacity: .5; }
```

`+ ` and `- ` prefixes are removed before lexing, while keeping lexer state
across lines. Set `Options.CodeAnnotations = false` to preserve literal markers.
Disabling code highlighting also disables annotations and preserves literal
code. Annotation styles belong to your application and should be chosen for
each light or dark theme.
