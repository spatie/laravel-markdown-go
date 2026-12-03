package markdown_test

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	markdown "github.com/spatie/laravel-markdown-go"
	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func newApp(t testing.TB, pkg laravel.Package, options ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pkg},
		Views:    fstest.MapFS{"page.html": {Data: []byte(`{{markdown .Source}}`)}},
		Register: func(app *laravel.Registrar) error {
			app.CacheStore("markdown-tests", cache.NewMemoryStore())
			return nil
		},
		Routes: laravel.Routes{Bare: func(router *routing.Router, _ *config.Config) {
			router.Get("/markdown", func(r *web.Request) *web.Response {
				return web.View("page", map[string]any{"Source": "# Title"})
			})
			router.Get("/component", func(r *web.Request) *web.Response {
				return web.View("markdown::markdown", map[string]any{"Source": "# Title", "Attrs": map[string]any{"class": "article", "data-label": `a"<b>`}})
			})
			router.Get("/override", func(r *web.Request) *web.Response {
				service, err := markdown.From(r).With(func(o *markdown.Options) { o.RenderAnchors = false })
				if err != nil {
					return web.Fail(err)
				}
				return web.View("markdown::markdown", map[string]any{"Source": "# Title", "Renderer": service})
			})
		}},
	}, options...)
}

func TestNativeViewsAndPerComponentOptions(t *testing.T) {
	client := newApp(t, markdown.New())
	client.Get("/markdown").AssertOK().AssertSee(`<h1 id="title">Title</h1>`)
	client.Get("/component").AssertOK().AssertSee(`class="article"`).AssertSee(`data-label="a&#34;&lt;b&gt;"`).AssertSee(`<h1 id="title">Title</h1>`)
	client.Get("/override").AssertOK().AssertSee(`<h1>Title</h1>`)
	client.Get("/markdown").AssertOK().AssertSee(`id="title"`)
}

func TestEnvironmentOverridesAndIsolatedRegistration(t *testing.T) {
	pkg := markdown.New()
	first := newApp(t, pkg, laraveltest.Env(map[string]string{"MARKDOWN_ANCHORS": "false"}))
	second := newApp(t, pkg)
	first.Get("/markdown").AssertOK().AssertSee(`<h1>Title</h1>`)
	second.Get("/markdown").AssertOK().AssertSee(`id="title"`)
	override := newApp(t, markdown.New(func(cfg *markdown.Config) { cfg.Options.RenderAnchors = true }), laraveltest.Env(map[string]string{"MARKDOWN_ANCHORS": "false"}))
	override.Get("/markdown").AssertOK().AssertSee(`id="title"`)

	for _, seconds := range []string{"0", "9223372036"} {
		client := newApp(t, markdown.New(), laraveltest.Env(map[string]string{"MARKDOWN_CACHE_SECONDS": seconds}))
		client.Get("/markdown").AssertOK().AssertSee(`id="title"`)
	}
}

type replacement struct {
	anchors bool
	calls   *atomic.Int32
	fail    error
}

func (r replacement) CacheKey() string { return fmt.Sprintf("replacement-v1:%t", r.anchors) }
func (r replacement) ConvertToHTML(_ context.Context, source string) (markdown.Content, error) {
	n := r.calls.Add(1)
	if r.fail != nil {
		return markdown.Content{}, r.fail
	}
	return markdown.Content{HTML: fmt.Sprintf("<p>replacement %t %s %d</p>", r.anchors, template.HTMLEscapeString(source), n)}, nil
}

func TestReplacementRendererIsUsedInServiceViewsAndOverrides(t *testing.T) {
	var calls atomic.Int32
	client := newApp(t, markdown.New(func(cfg *markdown.Config) {
		cfg.CacheEnabled = false
		cfg.RendererFactory = func(o markdown.Options) (markdown.Renderer, error) {
			return replacement{anchors: o.RenderAnchors, calls: &calls}, nil
		}
	}))
	client.Get("/markdown").AssertOK().AssertSee("replacement true # Title 1")
	client.Get("/component").AssertOK().AssertSee("replacement true # Title 2")
	client.Get("/override").AssertOK().AssertSee("replacement false # Title 3")
	got, err := markdown.From(client.Context()).ToHTML(client.Context(), "outside")
	if err != nil || !strings.Contains(got, "replacement true outside 4") {
		t.Fatalf("%s: %v", got, err)
	}
}

func TestNativeCacheHitsExpiryStoresAndDisabledCaching(t *testing.T) {
	for _, store := range []string{"", "markdown-tests"} {
		t.Run("store="+store, func(t *testing.T) {
			var calls atomic.Int32
			client := newApp(t, markdown.New(func(cfg *markdown.Config) {
				cfg.CacheStore = store
				cfg.CacheDuration = time.Minute
				cfg.RendererFactory = func(o markdown.Options) (markdown.Renderer, error) {
					return replacement{anchors: o.RenderAnchors, calls: &calls}, nil
				}
			}))
			ctx := client.Context()
			service := markdown.From(ctx)
			first, err := service.ToHTML(ctx, "first")
			if err != nil {
				t.Fatal(err)
			}
			second, err := service.ToHTML(ctx, "first")
			if err != nil || second != first || !strings.Contains(second, "first 1") {
				t.Fatalf("%s / %s: %v", first, second, err)
			}
			if store != "" {
				if _, ok, err := cache.Get[string](ctx, service.CacheKey("first")); ok || err != nil {
					t.Fatalf("named entry leaked into default store: %v %v", ok, err)
				}
			}
			other, err := service.With(func(o *markdown.Options) { o.RenderAnchors = false })
			if err != nil {
				t.Fatal(err)
			}
			got, err := other.ToHTML(ctx, "first")
			if err != nil || !strings.Contains(got, "replacement false first 2") {
				t.Fatalf("%s: %v", got, err)
			}
			client.Travel(2 * time.Minute)
			got, err = service.ToHTML(ctx, "first")
			if err != nil || !strings.Contains(got, "first 3") {
				t.Fatalf("%s: %v", got, err)
			}
		})
	}
	for _, change := range []func(*markdown.Config){
		func(cfg *markdown.Config) { cfg.CacheEnabled = false },
		func(cfg *markdown.Config) { cfg.CacheDuration = 0 },
	} {
		client := newApp(t, markdown.New(change))
		s := markdown.From(client.Context())
		if _, err := s.ToHTML(context.Background(), "# Uncached"); err != nil {
			t.Fatal(err)
		}
		if ok, err := cache.Has(client.Context(), s.CacheKey("# Uncached")); ok || err != nil {
			t.Fatalf("disabled cache wrote entry: %v %v", ok, err)
		}
	}
}

func TestErrorsAreNotCachedAndConvertBypassesHTMLCache(t *testing.T) {
	failure := errors.New("renderer failed")
	var calls atomic.Int32
	client := newApp(t, markdown.New(func(cfg *markdown.Config) {
		cfg.RendererFactory = func(markdown.Options) (markdown.Renderer, error) {
			return replacement{calls: &calls, fail: failure}, nil
		}
	}))
	s := markdown.From(client.Context())
	for range 2 {
		if _, err := s.ToHTML(client.Context(), "bad"); !errors.Is(err, failure) {
			t.Fatal(err)
		}
	}
	if ok, err := cache.Has(client.Context(), s.CacheKey("bad")); ok || err != nil {
		t.Fatal("failed render cached")
	}
	front := newApp(t, markdown.New(func(cfg *markdown.Config) { cfg.Options.FrontMatter = true }))
	ctx := front.Context()
	source := "---\ntitle: Example\n---\n# Heading"
	if _, err := markdown.From(ctx).ToHTML(ctx, source); err != nil {
		t.Fatal(err)
	}
	content, err := markdown.From(ctx).ConvertToHTML(ctx, source)
	if err != nil || content.FrontMatter["title"] != "Example" {
		t.Fatalf("%+v: %v", content, err)
	}
}

type failingStore struct {
	cache.Store
	readError  error
	writeError error
}

func (s failingStore) Get(ctx context.Context, key string) ([]byte, error) {
	if s.readError != nil {
		return nil, s.readError
	}
	return s.Store.Get(ctx, key)
}

func (s failingStore) Put(context.Context, string, []byte, time.Duration) error {
	return s.writeError
}

func TestCacheFailuresPropagate(t *testing.T) {
	failure := errors.New("cache unavailable")
	for _, store := range []failingStore{
		{Store: cache.NewMemoryStore(), readError: failure},
		{Store: cache.NewMemoryStore(), writeError: failure},
	} {
		client := laraveltest.New(t, laravel.Options{
			Packages:    []laravel.Package{markdown.New(func(cfg *markdown.Config) { cfg.CacheStore = "broken" })},
			CacheStores: map[string]cache.Store{"broken": store},
		})
		if _, err := markdown.From(client.Context()).ToHTML(client.Context(), "# Title"); !errors.Is(err, failure) {
			t.Fatal(err)
		}
	}
}

func TestInvalidConfigurationStopsStartup(t *testing.T) {
	for _, setting := range [][2]string{
		{"MARKDOWN_ANCHORS", "perhaps"},
		{"MARKDOWN_CACHE_SECONDS", "not a number"},
		{"MARKDOWN_CACHE_SECONDS", "-1"},
		{"MARKDOWN_CACHE_SECONDS", "9223372037"},
		{"MARKDOWN_CACHE_SECONDS", "18446744074"},
		{"MARKDOWN_THEME", "missing-theme"},
	} {
		key, value := setting[0], setting[1]
		app, err := laravel.New(laravel.Options{
			Env:      config.NewEnv(map[string]string{"APP_ENV": "testing", key: value}),
			Packages: []laravel.Package{markdown.New()},
		})
		if app != nil {
			_ = app.Close()
		}
		if err == nil {
			t.Errorf("accepted %s=%q", key, value)
		}
	}
}
