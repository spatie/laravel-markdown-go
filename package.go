package markdown

import (
	"context"
	"crypto/sha256"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"time"

	"github.com/alecthomas/chroma/v2/styles"
	laravel "go.laravel.com"
	"go.laravel.com/cache"
)

// Config holds rendering and application cache settings.
type Config struct {
	Options      Options
	CacheEnabled bool
	CacheStore   string
	// CacheDuration defaults to one hour. Zero bypasses caching. Laravel Go
	// requires a finite lifetime, unlike PHP's rememberForever.
	CacheDuration time.Duration
	// RendererFactory replaces renderer_class and is also used for per-view overrides.
	RendererFactory func(Options) (Renderer, error)
}

// Package installs Markdown rendering, a template function and a wrapper view.
type Package struct{ configure []func(*Config) }

// New configures a package after reading environment defaults.
func New(configure ...func(*Config)) *Package { return &Package{configure: configure} }

//go:embed views
var views embed.FS

// Register installs fresh app-scoped state and may be called more than once.
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	opts := DefaultOptions()
	opts.HighlightCode = env.Bool("MARKDOWN_HIGHLIGHT_CODE", true)
	opts.RenderAnchors = env.Bool("MARKDOWN_ANCHORS", true)
	opts.RenderAnchorsAsLinks = env.Bool("MARKDOWN_ANCHOR_LINKS", false)
	opts.CodeAnnotations = env.Bool("MARKDOWN_CODE_ANNOTATIONS", true)
	opts.FrontMatter = env.Bool("MARKDOWN_FRONT_MATTER", false)
	theme := env.String("MARKDOWN_THEME", "github")
	opts.Theme = styles.Registry[theme]
	seconds := env.Int("MARKDOWN_CACHE_SECONDS", 3600)
	if seconds < 0 || int64(seconds) > (1<<63-1)/int64(time.Second) {
		return fmt.Errorf("markdown: MARKDOWN_CACHE_SECONDS is outside the supported duration range")
	}
	cfg := Config{Options: opts, CacheEnabled: env.Bool("MARKDOWN_CACHE_ENABLED", true), CacheStore: env.String("MARKDOWN_CACHE_STORE", ""), CacheDuration: time.Duration(seconds) * time.Second}
	for _, change := range p.configure {
		change(&cfg)
	}
	if cfg.CacheDuration < 0 {
		return fmt.Errorf("markdown: CacheDuration must not be negative")
	}
	if cfg.RendererFactory == nil {
		if cfg.Options.Theme == nil {
			return fmt.Errorf("markdown: unknown Chroma theme %q", theme)
		}
		cfg.RendererFactory = func(opts Options) (Renderer, error) {
			return NewRenderer(func(o *Options) { *o = opts })
		}
	}
	service, err := newService(cfg)
	if err != nil {
		return err
	}
	app.Services(service)
	files, err := fs.Sub(views, "views")
	if err != nil {
		return err
	}
	app.Views("markdown", files)
	app.ViewFuncs(func(ctx context.Context) template.FuncMap {
		return template.FuncMap{"markdown": func(source string, override ...*Service) (template.HTML, error) {
			selected := service
			if len(override) > 1 {
				return "", fmt.Errorf("markdown: expected at most one service override")
			}
			if len(override) == 1 && override[0] != nil {
				selected = override[0]
			}
			html, err := selected.ToHTML(ctx, source)
			return template.HTML(html), err
		}}
	})
	return nil
}

// Service applies the app's cache policy to the selected renderer.
type Service struct {
	config   Config
	renderer Renderer
}

func newService(cfg Config) (*Service, error) {
	renderer, err := cfg.RendererFactory(cfg.Options)
	if err != nil {
		return nil, fmt.Errorf("markdown renderer: %w", err)
	}
	if renderer == nil || renderer.CacheKey() == "" {
		return nil, fmt.Errorf("markdown: renderer must have a nonempty CacheKey")
	}
	return &Service{config: cfg, renderer: renderer}, nil
}

// From returns the Markdown service in the request, job or command context.
func From(ctx context.Context) *Service { return laravel.ServicesOf[*Service](ctx) }

// With returns a per-component copy. It uses the same configured renderer factory
// and cache store, while keeping the original service unchanged.
func (s *Service) With(changes ...func(*Options)) (*Service, error) {
	cfg := s.config
	for _, change := range changes {
		change(&cfg.Options)
	}
	return newService(cfg)
}

// CacheKey includes the source and every setting identified by the renderer.
func (s *Service) CacheKey(source string) string {
	return fmt.Sprintf("markdown:%x", sha256.Sum256([]byte(s.renderer.CacheKey()+"\x00"+source)))
}

// ToHTML renders using the native default or named Laravel cache. Cache and
// rendering errors propagate. Disabled caching does not need a framework context.
func (s *Service) ToHTML(ctx context.Context, source string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	render := func(ctx context.Context) (string, error) {
		content, err := s.renderer.ConvertToHTML(ctx, source)
		return content.HTML, err
	}
	if !s.config.CacheEnabled || s.config.CacheDuration == 0 {
		return render(ctx)
	}
	if s.config.CacheStore != "" {
		return cache.Named(ctx, s.config.CacheStore).Remember(ctx, s.CacheKey(source), s.config.CacheDuration, render)
	}
	return cache.Remember(ctx, s.CacheKey(source), s.config.CacheDuration, render)
}

// ConvertToHTML bypasses the HTML cache and retains front matter, like PHP.
func (s *Service) ConvertToHTML(ctx context.Context, source string) (Content, error) {
	if err := ctx.Err(); err != nil {
		return Content{}, err
	}
	return s.renderer.ConvertToHTML(ctx, source)
}

var _ laravel.Package = (*Package)(nil)
