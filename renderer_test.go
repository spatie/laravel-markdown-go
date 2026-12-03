package markdown_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/styles"
	markdown "github.com/spatie/laravel-markdown-go"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

func TestToHTML(t *testing.T) {
	html, err := markdown.ToHTML(t.Context(), "# Title")
	if err != nil || html != "<h1 id=\"title\">Title</h1>\n" {
		t.Fatalf("default HTML = %q, %v", html, err)
	}
	html, err = markdown.ToHTML(t.Context(), "# Title\n\n~~removed~~", func(o *markdown.Options) {
		o.RenderAnchors = false
	}, func(o *markdown.Options) {
		o.ExtensionKey = "gfm-v1"
		o.Configure = extension.GFM.Extend
	})
	if err != nil || html != "<h1>Title</h1>\n<p><del>removed</del></p>\n" {
		t.Fatalf("custom HTML = %q, %v", html, err)
	}
	if _, err := markdown.ToHTML(t.Context(), "# Title", func(o *markdown.Options) { o.Theme = nil }); err == nil {
		t.Fatal("invalid options accepted")
	}
	if _, err := markdown.ToHTML(t.Context(), "---\ntitle: [\n---\n# Title", func(o *markdown.Options) { o.FrontMatter = true }); err == nil {
		t.Fatal("invalid front matter accepted")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := markdown.ToHTML(ctx, "# Title"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation = %v", err)
	}
}

func newRenderer(t testing.TB, configure ...func(*markdown.Options)) *markdown.MarkdownRenderer {
	t.Helper()
	r, err := markdown.NewRenderer(configure...)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func render(t testing.TB, r *markdown.MarkdownRenderer, source string) string {
	t.Helper()
	html, err := r.ToHTML(t.Context(), source)
	if err != nil {
		t.Fatal(err)
	}
	return html
}

func TestCommonMarkAnchorsAndSafeDefaults(t *testing.T) {
	r := newRenderer(t)
	html := render(t, r, "# Café *Guide*\n\n# Café Guide\n\n# Café Guide 2\n\n# Café Guide\n\n# !!!\n\n[site](https://spatie.be)\n\n<script>alert(1)</script>\n\n[x](javascript:alert(1))\n\n```unknown\n<script>bad()</script>\n```\n")
	for _, want := range []string{`id="cafe-guide"`, `id="cafe-guide-2"`, `id="cafe-guide-2-2"`, `id="cafe-guide-3"`, `id="section"`, `<em>Guide</em>`, `href="https://spatie.be"`, "&lt;script&gt;"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in %s", want, html)
		}
	}
	for _, unsafe := range []string{"<script>", `href="javascript:`} {
		if strings.Contains(html, unsafe) {
			t.Errorf("unsafe output: %s", html)
		}
	}
	if got := render(t, r, "# A &amp; B `code` ![alt](x) <i>Hi</i>"); !strings.Contains(got, `id="a-and-b-code-alt-hi"`) {
		t.Fatal(got)
	}
	linked := newRenderer(t, func(o *markdown.Options) { o.RenderAnchorsAsLinks = true })
	if got := render(t, linked, "# Title"); !strings.Contains(got, `<h1 id="title">Title <a class="heading-anchor" href="#title"`) {
		t.Fatal(got)
	}
	plain := newRenderer(t, func(o *markdown.Options) { o.RenderAnchors = false; o.RenderAnchorsAsLinks = true })
	if got := render(t, plain, "# Title"); got != "<h1>Title</h1>\n" {
		t.Fatal(got)
	}
	trusted := newRenderer(t, func(o *markdown.Options) { o.UnsafeHTML = true })
	if got := render(t, trusted, "<b>Trusted</b>"); !strings.Contains(got, "<b>Trusted</b>") {
		t.Fatal(got)
	}
}

func TestHighlightingThemesAndAnnotations(t *testing.T) {
	source := "```go{1,3-4}{2-3}\npackage main\n+ var added = 1\n- var removed = 2\nvar end = 4\n```"
	r := newRenderer(t)
	html := render(t, r, source)
	for _, want := range []string{`class="chroma has-focus"`, `class="line highlight"`, `class="line focus add"`, `class="line highlight focus del"`, `style="color:`, "package", "removed"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in %s", want, html)
		}
	}
	disabled := newRenderer(t, func(o *markdown.Options) { o.HighlightCode = false })
	if got := render(t, disabled, source); !strings.Contains(got, "+ var added = 1\n- var removed = 2") || strings.Contains(got, "<span") {
		t.Fatal(got)
	}
	literal := newRenderer(t, func(o *markdown.Options) { o.CodeAnnotations = false })
	if got := render(t, literal, "```text\n+ keep\n- keep\n```"); strings.Contains(got, `class="line add"`) || !strings.Contains(got, "+ keep") {
		t.Fatal(got)
	}
	dark := newRenderer(t, func(o *markdown.Options) { o.Theme = styles.Get("github-dark") })
	if render(t, dark, source) == html {
		t.Fatal("theme did not change output")
	}
	dual := newRenderer(t, func(o *markdown.Options) { o.DarkTheme = styles.Get("github-dark") })
	if got := render(t, dual, source); !strings.Contains(got, "--markdown-color-dark:") || !strings.Contains(got, "--markdown-background-color-dark:") {
		t.Fatal(got)
	}
	custom, err := chroma.NewStyle("custom", chroma.StyleEntries{chroma.Background: "bg:#123456", chroma.Keyword: "#abcdef"})
	if err != nil {
		t.Fatal(err)
	}
	customRenderer := newRenderer(t, func(o *markdown.Options) { o.Theme = custom })
	if got := render(t, customRenderer, source); !strings.Contains(got, "#123456") || !strings.Contains(got, "#abcdef") {
		t.Fatal(got)
	}
	derived, err := custom.Builder().Add(chroma.Keyword, "#fedcba").Build()
	if err != nil {
		t.Fatal(err)
	}
	derivedRenderer := newRenderer(t, func(o *markdown.Options) { o.Theme = derived })
	if got := render(t, derivedRenderer, source); !strings.Contains(got, "#fedcba") || derivedRenderer.CacheKey() == customRenderer.CacheKey() {
		t.Fatal(got)
	}
	for _, bad := range []string{"{0}", "{3-2}", "{word}", "{1}{2}{3}", "{1", "{1,,2}"} {
		_, err := r.ToHTML(t.Context(), "```go"+bad+"\npackage main\n```")
		if !errors.Is(err, markdown.ErrInvalidAnnotation) {
			t.Errorf("%s: %v", bad, err)
		}
	}
	if got := render(t, r, "```text{1-9223372036854775807}\none\n```"); !strings.Contains(got, `class="line highlight"`) {
		t.Fatal(got)
	}
	for _, language := range []string{"php", "bash", "go", "js", "unknown", ""} {
		render(t, r, "```"+language+"\n\n```")
		render(t, r, "```"+language+"\n```")
	}
}

func TestFrontMatter(t *testing.T) {
	r := newRenderer(t, func(o *markdown.Options) { o.FrontMatter = true })
	source := "---\r\ntitle: A title\r\nfood: [Pizza, Pasta]\r\n---\r\n# Heading\n"
	content, err := r.ConvertToHTML(t.Context(), source)
	if err != nil {
		t.Fatal(err)
	}
	if content.FrontMatter["title"] != "A title" || len(content.FrontMatter["food"].([]any)) != 2 || content.HTML != "<h1 id=\"heading\">Heading</h1>\n" {
		t.Fatalf("%+v", content)
	}
	if _, err := r.ConvertToHTML(t.Context(), "---\ntitle: [bad\n---\n# Heading"); err == nil {
		t.Fatal("invalid YAML accepted")
	}
	if got := render(t, r, "---\ntitle: ordinary markdown"); !strings.Contains(got, "ordinary markdown") {
		t.Fatal(got)
	}
	if got := render(t, newRenderer(t), source); !strings.Contains(got, "food:") {
		t.Fatal(got)
	}
}

type dividerRenderer struct{}

func (dividerRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindThematicBreak, func(w util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			_, err := w.WriteString("<hr class=\"custom\">\n")
			return ast.WalkSkipChildren, err
		}
		return ast.WalkContinue, nil
	})
}

type atParser struct{}

func (atParser) Trigger() []byte { return []byte{'@'} }
func (atParser) Parse(_ ast.Node, reader text.Reader, _ parser.Context) ast.Node {
	reader.Advance(1)
	return ast.NewString([]byte("replaced"))
}

func TestExtensionsRenderersAndInlineParsers(t *testing.T) {
	r := newRenderer(t, func(o *markdown.Options) {
		o.ExtensionKey = "gfm-footnotes-custom-divider-at-v1"
		o.Configure = func(md goldmark.Markdown) {
			extension.GFM.Extend(md)
			extension.Footnote.Extend(md)
			md.Renderer().AddOptions(renderer.WithNodeRenderers(util.Prioritized(dividerRenderer{}, 100)))
			md.Parser().AddOptions(parser.WithInlineParsers(util.Prioritized(atParser{}, 100)))
		}
	})
	html := render(t, r, "~~gone~~ @\n\n---\n\nHere[^1]\n\n[^1]: My footnote\n\n|a|b|\n|-|-|\n|c|d|")
	for _, want := range []string{"<del>gone</del> replaced", `<hr class="custom">`, "My footnote", "<table>"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in %s", want, html)
		}
	}
	if _, err := markdown.NewRenderer(func(o *markdown.Options) { o.Configure = func(goldmark.Markdown) {} }); err == nil {
		t.Fatal("missing extension identity accepted")
	}
}

func TestCacheIdentityAndConcurrentRendering(t *testing.T) {
	r := newRenderer(t)
	for _, change := range []func(*markdown.Options){
		func(o *markdown.Options) { o.HighlightCode = false },
		func(o *markdown.Options) { o.RenderAnchors = false },
		func(o *markdown.Options) { o.RenderAnchorsAsLinks = true },
		func(o *markdown.Options) { o.CodeAnnotations = false },
		func(o *markdown.Options) { o.FrontMatter = true },
		func(o *markdown.Options) { o.UnsafeHTML = true },
		func(o *markdown.Options) { o.Theme = styles.Get("github-dark") },
		func(o *markdown.Options) { o.DarkTheme = styles.Get("github-dark") },
		func(o *markdown.Options) { o.ExtensionKey = "v2" },
	} {
		if newRenderer(t, change).CacheKey() == r.CacheKey() {
			t.Fatal("output settings share a cache identity")
		}
	}
	if newRenderer(t).CacheKey() != r.CacheKey() {
		t.Fatal("cache identity not deterministic")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := r.ToHTML(ctx, "# Title"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			got, err := r.ToHTML(t.Context(), "# Repeat\n\n# Repeat\n\n```go\npackage main\n```")
			if err != nil || !strings.Contains(got, `id="repeat-2"`) {
				t.Errorf("%s: %v", got, err)
			}
		})
	}
	wg.Wait()
}

func ExampleMarkdownRenderer_ToHTML() {
	renderer, err := markdown.NewRenderer()
	if err != nil {
		panic(err)
	}
	html, err := renderer.ToHTML(context.Background(), "# My title")
	if err != nil {
		panic(err)
	}
	fmt.Print(html)
	// Output: <h1 id="my-title">My title</h1>
}
