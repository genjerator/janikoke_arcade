// Package handlers wires HTTP routes to the data packages and templ views.
package handlers

import (
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/a-h/templ"

	"github.com/janikoke/arcade/internal/blog"
	"github.com/janikoke/arcade/internal/config"
	"github.com/janikoke/arcade/internal/games"
	"github.com/janikoke/arcade/internal/seo"
	"github.com/janikoke/arcade/internal/view"
	"github.com/janikoke/arcade/views/pages"
)

// App holds shared dependencies for all handlers.
type App struct {
	cfg      *config.Config
	site     view.Site
	catalog  *games.Catalog
	blog     *blog.Store
	log      *slog.Logger
	staticFS fs.FS
	cabalFS  fs.FS
}

// New constructs an App. cabalFS holds the built Cabal demo served at /cabal.
func New(cfg *config.Config, cat *games.Catalog, store *blog.Store, staticFS, cabalFS fs.FS, log *slog.Logger) *App {
	return &App{
		cfg:      cfg,
		site:     view.NewSite(cfg, time.Now().Year()),
		catalog:  cat,
		blog:     store,
		log:      log,
		staticFS: staticFS,
		cabalFS:  cabalFS,
	}
}

// Routes builds the http.Handler with all routes registered.
func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", a.home)
	mux.HandleFunc("GET /games", a.gamesCatalog)
	mux.HandleFunc("GET /games/{slug}", a.gameDetail)
	mux.HandleFunc("GET /blog", a.blogList)
	mux.HandleFunc("GET /blog/{slug}", a.blogPost)
	mux.HandleFunc("GET /about", a.about)
	mux.HandleFunc("GET /contact", a.contact)
	mux.HandleFunc("GET /sitemap.xml", a.sitemap)
	mux.HandleFunc("GET /robots.txt", a.robots)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok"))
	})

	// Static assets with long-lived caching.
	fileServer := http.FileServerFS(a.staticFS)
	mux.Handle("GET /static/", cacheControl(fileServer, "public, max-age=86400"))

	// Cabal (Commando Siege) is a small static JS game served in-process at
	// /cabal (no subdomain). By default it comes from the embedded build in
	// cabal/; CABAL_DIR overrides that with a directory on disk for local dev
	// against an un-embedded build.
	if a.cfg.CabalDir != "" {
		cabal := http.StripPrefix("/cabal/", http.FileServer(http.Dir(a.cfg.CabalDir)))
		mux.Handle("GET /cabal/", cacheControl(cabal, "public, max-age=3600"))
	} else {
		cabal := http.FileServerFS(a.cabalFS)
		mux.Handle("GET /cabal/", cacheControl(cabal, "public, max-age=3600"))
	}

	// Catch-all 404 for anything not matched above.
	mux.HandleFunc("GET /", a.notFound)

	return mux
}

// --- Page handlers ---------------------------------------------------------

func (a *App) home(w http.ResponseWriter, r *http.Request) {
	featured := a.featuredGame()
	collection := a.resolveAll(a.catalog.All())
	posts := a.blog.Latest(3)

	meta := view.Meta{
		Title:       a.cfg.SiteName + " — Retro arcade. Insert coin? No. Just play.",
		Description: "A reborn 1980s arcade on the modern web — discover and play reborn 8-bit games, wrapped in the unmistakable glow of a ZX Spectrum loading screen.",
		Path:        "/",
		OGImage:     "/static/images/og-default.svg",
		ShowLoader:  true,
		StructuredData: []string{
			seo.WebSiteLD(a.site),
			seo.OrganizationLD(a.site),
		},
	}
	a.render(w, r, http.StatusOK, pages.Home(a.site, meta, featured, collection, posts))
}

func (a *App) gamesCatalog(w http.ResponseWriter, r *http.Request) {
	active := view.NormalizeFilter(r.URL.Query().Get("filter"))
	list := a.resolveAll(a.filterGames(active))

	// HTMX requests receive only the swappable catalog region.
	if r.Header.Get("HX-Request") == "true" {
		a.render(w, r, http.StatusOK, pages.CatalogBody(view.GameFilters(), active, list))
		return
	}

	meta := view.Meta{
		Title:       "Games — " + a.cfg.SiteName,
		Description: "Browse the Janikoke Arcade games catalog. Jumping Jack is playable now; more retro games are coming soon.",
		Path:        "/games", // canonical ignores ?filter to avoid thin duplicate pages
		OGImage:     "/static/images/og-default.svg",
		StructuredData: []string{
			seo.BreadcrumbLD(a.site, [][2]string{{"Home", "/"}, {"Games", "/games"}}),
		},
	}
	a.render(w, r, http.StatusOK, pages.GamesCatalog(a.site, meta, view.GameFilters(), active, list))
}

func (a *App) gameDetail(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	g, ok := a.catalog.Get(slug)
	if !ok {
		a.notFound(w, r)
		return
	}
	g = a.resolve(g)
	related := a.resolveAll(a.catalog.Related(slug, 3))

	meta := view.Meta{
		Title:       g.Title + " — " + a.cfg.SiteName,
		Description: g.ShortDescription,
		Path:        "/games/" + g.Slug,
		OGType:      "website",
		OGImage:     g.Thumbnail,
		StructuredData: []string{
			seo.VideoGameLD(a.site, g),
			seo.BreadcrumbLD(a.site, [][2]string{{"Home", "/"}, {"Games", "/games"}, {g.Title, "/games/" + g.Slug}}),
		},
	}
	a.render(w, r, http.StatusOK, pages.GameDetail(a.site, meta, g, related))
}

func (a *App) blogList(w http.ResponseWriter, r *http.Request) {
	meta := view.Meta{
		Title:       "Blog — " + a.cfg.SiteName,
		Description: "Development notes from building Janikoke Arcade: engineering, pixel art and retro gaming history.",
		Path:        "/blog",
		OGImage:     "/static/images/og-default.svg",
		StructuredData: []string{
			seo.BreadcrumbLD(a.site, [][2]string{{"Home", "/"}, {"Blog", "/blog"}}),
		},
	}
	a.render(w, r, http.StatusOK, pages.BlogList(a.site, meta, a.blog.Published()))
}

func (a *App) blogPost(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	p, ok := a.blog.Get(slug)
	if !ok {
		a.notFound(w, r)
		return
	}
	related := a.blog.Related(slug, 3)

	meta := view.Meta{
		Title:       p.Title + " — " + a.cfg.SiteName,
		Description: p.Description,
		Path:        "/blog/" + p.Slug,
		OGType:      "article",
		OGImage:     p.Image,
		StructuredData: []string{
			seo.ArticleLD(a.site, p),
			seo.BreadcrumbLD(a.site, [][2]string{{"Home", "/"}, {"Blog", "/blog"}, {p.Title, "/blog/" + p.Slug}}),
		},
	}
	a.render(w, r, http.StatusOK, pages.PostPage(a.site, meta, p, related))
}

func (a *App) about(w http.ResponseWriter, r *http.Request) {
	meta := view.Meta{
		Title:       "About — " + a.cfg.SiteName,
		Description: "What Janikoke Arcade is, why we built it, and how the collection will grow over time.",
		Path:        "/about",
		OGImage:     "/static/images/og-default.svg",
	}
	a.render(w, r, http.StatusOK, pages.About(a.site, meta))
}

func (a *App) contact(w http.ResponseWriter, r *http.Request) {
	meta := view.Meta{
		Title:       "Contact — " + a.cfg.SiteName,
		Description: "Get in touch with Janikoke Arcade.",
		Path:        "/contact",
		OGImage:     "/static/images/og-default.svg",
	}
	a.render(w, r, http.StatusOK, pages.Contact(a.site, meta))
}

func (a *App) notFound(w http.ResponseWriter, r *http.Request) {
	meta := view.Meta{
		Title:       "Page not found — " + a.cfg.SiteName,
		Description: "The page you were looking for could not be found.",
		Path:        r.URL.Path,
		Robots:      "noindex",
	}
	a.render(w, r, http.StatusNotFound,
		pages.ErrorPage(a.site, meta, "404", "Game over", "This screen does not exist. The cartridge may have been pulled, or the URL mistyped."))
}

// --- SEO endpoints ---------------------------------------------------------

func (a *App) sitemap(w http.ResponseWriter, r *http.Request) {
	if err := seo.WriteSitemap(w, a.cfg, a.catalog, a.blog); err != nil {
		a.log.Error("sitemap", "error", err)
	}
}

func (a *App) robots(w http.ResponseWriter, r *http.Request) {
	seo.WriteRobots(w, a.cfg)
}

// --- Helpers ---------------------------------------------------------------

func (a *App) render(w http.ResponseWriter, r *http.Request, status int, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := c.Render(r.Context(), w); err != nil {
		a.log.Error("render", "path", r.URL.Path, "error", err)
	}
}

// resolve fills in the effective external play URL from config/metadata.
func (a *App) resolve(g games.Game) games.Game {
	if g.ExternalURL == "" && g.ID == "jumping-jack" {
		g.ExternalURL = a.cfg.JumpingJackURL
	}
	return g
}

func (a *App) resolveAll(list []games.Game) []games.Game {
	out := make([]games.Game, len(list))
	for i, g := range list {
		out[i] = a.resolve(g)
	}
	return out
}

func (a *App) featuredGame() games.Game {
	if f := a.catalog.Featured(); len(f) > 0 {
		return a.resolve(f[0])
	}
	if av := a.catalog.Available(); len(av) > 0 {
		return a.resolve(av[0])
	}
	return games.Game{}
}

func (a *App) filterGames(active string) []games.Game {
	switch active {
	case "all":
		return a.catalog.All()
	case "available":
		return a.catalog.Available()
	case "coming-soon":
		return a.catalog.ComingSoon()
	default: // genre keys (e.g. platform, arcade), when re-added to GameFilters
		var out []games.Game
		for _, g := range a.catalog.All() {
			if strings.EqualFold(g.Genre, active) {
				out = append(out, g)
			}
		}
		return out
	}
}

func cacheControl(h http.Handler, value string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", value)
		h.ServeHTTP(w, r)
	})
}
