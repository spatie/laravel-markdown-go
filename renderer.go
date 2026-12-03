// Package markdown renders Markdown with heading anchors and highlighted code.
package markdown

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/gosimple/slug"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	goldhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"gopkg.in/yaml.v3"
)

// Content contains rendered HTML and optional YAML front matter.
type Content struct {
	HTML        string
	FrontMatter map[string]any
}

// Renderer is the replacement boundary for both programmatic and view rendering.
// CacheKey must identify every output-affecting setting and implementation version.
type Renderer interface {
	ConvertToHTML(context.Context, string) (Content, error)
	CacheKey() string
}

// Options configure the default renderer. Configure can register any Goldmark
// extension, parser or node renderer. Callbacks and styles must be safe for
// concurrent use and must not be changed after construction.
type Options struct {
	HighlightCode        bool
	Theme                *chroma.Style
	DarkTheme            *chroma.Style
	RenderAnchors        bool
	RenderAnchorsAsLinks bool
	CodeAnnotations      bool
	FrontMatter          bool
	UnsafeHTML           bool
	Configure            func(goldmark.Markdown)
	// ExtensionKey identifies all behavior added by Configure. Change it when
	// extensions or their settings change. Required when Configure is set.
	ExtensionKey string
}

// DefaultOptions returns PHP-compatible rendering features with safe HTML defaults.
func DefaultOptions() Options {
	return Options{HighlightCode: true, Theme: styles.Get("github"), RenderAnchors: true, CodeAnnotations: true}
}

// MarkdownRenderer renders without a framework context or implicit cache.
// It is safe to reuse concurrently when its configured extensions are too.
type MarkdownRenderer struct {
	options Options
	key     string
}

// NewRenderer constructs a renderer, applying changes to DefaultOptions.
func NewRenderer(changes ...func(*Options)) (*MarkdownRenderer, error) {
	opts := DefaultOptions()
	for _, change := range changes {
		change(&opts)
	}
	if opts.Configure != nil && opts.ExtensionKey == "" {
		return nil, fmt.Errorf("markdown: Configure requires an ExtensionKey")
	}
	if opts.Theme == nil {
		return nil, fmt.Errorf("markdown: Theme must not be nil")
	}
	identity, _ := json.Marshal([]any{opts.HighlightCode, styleEntries(opts.Theme), styleEntries(opts.DarkTheme), opts.RenderAnchors, opts.RenderAnchorsAsLinks, opts.CodeAnnotations, opts.FrontMatter, opts.UnsafeHTML, opts.ExtensionKey})
	return &MarkdownRenderer{options: opts, key: fmt.Sprintf("markdown:v0.1.0:%x", sha256.Sum256(identity))}, nil
}

// ToHTML configures a standalone renderer and renders without caching.
// Use NewRenderer to reuse a renderer or retain front matter with ConvertToHTML.
func ToHTML(ctx context.Context, source string, changes ...func(*Options)) (string, error) {
	renderer, err := NewRenderer(changes...)
	if err != nil {
		return "", err
	}
	return renderer.ToHTML(ctx, source)
}

func styleEntries(style *chroma.Style) map[string]string {
	if style == nil {
		return nil
	}
	entries := map[string]string{}
	for _, token := range style.Types() {
		entries[token.String()] = style.Get(token).String()
	}
	return entries
}

// CacheKey identifies the immutable renderer settings, including custom themes.
func (r *MarkdownRenderer) CacheKey() string { return r.key }

// ToHTML renders an HTML fragment without caching.
func (r *MarkdownRenderer) ToHTML(ctx context.Context, source string) (string, error) {
	content, err := r.ConvertToHTML(ctx, source)
	return content.HTML, err
}

// ConvertToHTML renders HTML and retains front matter when enabled.
// Raw HTML and unsafe URLs are omitted unless UnsafeHTML is enabled. Extensions
// produce trusted HTML and are responsible for escaping their own output.
func (r *MarkdownRenderer) ConvertToHTML(ctx context.Context, source string) (Content, error) {
	if err := ctx.Err(); err != nil {
		return Content{}, err
	}
	input := []byte(source)
	var metadata map[string]any
	if r.options.FrontMatter {
		var err error
		input, metadata, err = frontMatter(input)
		if err != nil {
			return Content{}, err
		}
	}
	md := goldmark.New()
	if r.options.UnsafeHTML {
		md.Renderer().AddOptions(goldhtml.WithUnsafe())
	}
	md.Renderer().AddOptions(renderer.WithNodeRenderers(util.Prioritized(&nodeRenderer{options: r.options}, 500)))
	if r.options.Configure != nil {
		r.options.Configure(md)
	}
	document := md.Parser().Parse(text.NewReader(input), parser.WithContext(parser.NewContext()))
	if r.options.RenderAnchors {
		ids := map[string]bool{}
		_ = ast.Walk(document, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
			if h, ok := n.(*ast.Heading); ok && entering {
				var visible strings.Builder
				_ = ast.Walk(h, func(child ast.Node, entering bool) (ast.WalkStatus, error) {
					if entering {
						switch child := child.(type) {
						case *ast.Text:
							visible.Write(child.Value(input))
						case *ast.String:
							visible.Write(child.Value)
						case *ast.AutoLink:
							visible.Write(child.Label(input))
						}
					}
					return ast.WalkContinue, nil
				})
				base := slug.Make(html.UnescapeString(visible.String()))
				if base == "" {
					base = "section"
				}
				id := base
				for suffix := 2; ids[id]; suffix++ {
					id = base + "-" + strconv.Itoa(suffix)
				}
				ids[id] = true
				h.SetAttributeString("id", []byte(id))
			}
			return ast.WalkContinue, nil
		})
	}
	var output bytes.Buffer
	if err := md.Renderer().Render(&output, input, document); err != nil {
		return Content{}, fmt.Errorf("markdown render: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return Content{}, err
	}
	return Content{HTML: output.String(), FrontMatter: metadata}, nil
}

func frontMatter(source []byte) ([]byte, map[string]any, error) {
	lines := bytes.SplitAfter(source, []byte("\n"))
	if string(bytes.TrimRight(lines[0], "\r\n")) != "---" {
		return source, nil, nil
	}
	offset := len(lines[0])
	for _, line := range lines[1:] {
		marker := string(bytes.TrimRight(line, "\r\n"))
		if marker == "---" || marker == "..." {
			var values map[string]any
			if err := yaml.Unmarshal(source[len(lines[0]):offset], &values); err != nil {
				return nil, nil, fmt.Errorf("markdown front matter: %w", err)
			}
			return source[offset+len(line):], values, nil
		}
		offset += len(line)
	}
	return source, nil, nil
}

type nodeRenderer struct{ options Options }

func (r *nodeRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	if r.options.RenderAnchors {
		reg.Register(ast.KindHeading, r.heading)
	}
	reg.Register(ast.KindFencedCodeBlock, r.code)
}

func (r *nodeRenderer) heading(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	h := n.(*ast.Heading)
	id, _ := h.AttributeString("id")
	anchor := html.EscapeString(string(id.([]byte)))
	if entering {
		_, _ = fmt.Fprintf(w, "<h%d", h.Level)
		goldhtml.RenderAttributes(w, h, goldhtml.HeadingAttributeFilter)
		_ = w.WriteByte('>')
	} else {
		if r.options.RenderAnchorsAsLinks {
			_, _ = fmt.Fprintf(w, ` <a class="heading-anchor" href="#%s" aria-label="Link to this section">#</a>`, anchor)
		}
		_, _ = fmt.Fprintf(w, "</h%d>\n", h.Level)
	}
	return ast.WalkContinue, nil
}

func (r *nodeRenderer) code(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	block := n.(*ast.FencedCodeBlock)
	var code bytes.Buffer
	for i := 0; i < block.Lines().Len(); i++ {
		line := block.Lines().At(i)
		code.Write(line.Value(source))
	}
	info := ""
	if block.Info != nil {
		info = string(block.Info.Value(source))
	}
	output, err := renderCode(code.String(), info, r.options)
	if err != nil {
		return ast.WalkStop, err
	}
	_, err = w.WriteString(output)
	return ast.WalkSkipChildren, err
}
