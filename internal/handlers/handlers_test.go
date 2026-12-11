package handlers

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/janikoke/arcade/internal/blog"
	"github.com/janikoke/arcade/internal/config"
	"github.com/janikoke/arcade/internal/games"
)

func testApp(t *testing.T) http.Handler {
	t.Helper()
	cat, err := games.New([]games.Game{
		{ID: "jumping-jack", Title: "Jumping Jack", Slug: "jumping-jack", Genre: "Platform",
			Status: games.StatusAvailable, Featured: true, ShortDescription: "Jump!"},
		{ID: "x", Title: "Xeno", Slug: "xeno", Genre: "Puzzle", Status: games.StatusComingSoon},
	})
	if err != nil {
		t.Fatal(err)
	}
	store, err := blog.Load(fstest.MapFS{
		"content/blog/post.md": {Data: []byte("---\ntitle: Post\nslug: post\ndate: \"2026-01-01\"\n---\nBody")},
	}, "content/blog")
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		SiteURL: "https://example.test", SiteName: "Test Arcade",
		JumpingJackURL: "https://play.example.test",
	}
	staticFS := fstest.MapFS{"static/css/app.css": {Data: []byte("/* css */")}}
	cabalFS := fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>Cabal</title>")}}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(cfg, cat, store, staticFS, cabalFS, log).Routes()
}

func get(t *testing.T, h http.Handler, path string, hx bool) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if hx {
		req.Header.Set("HX-Request", "true")
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func TestRoutesStatus(t *testing.T) {
	h := testApp(t)
	cases := []struct {
		path string
		code int
	}{
		{"/", 200}, {"/games", 200}, {"/games/jumping-jack", 200},
		{"/games/missing", 404}, {"/blog", 200}, {"/blog/post", 200},
		{"/blog/missing", 404}, {"/about", 200}, {"/contact", 200},
		{"/sitemap.xml", 200}, {"/robots.txt", 200}, {"/healthz", 200},
		{"/static/css/app.css", 200}, {"/totally-unknown", 404},
	}
	for _, c := range cases {
		rr := get(t, h, c.path, false)
		if rr.Code != c.code {
			t.Errorf("%s: want %d, got %d", c.path, c.code, rr.Code)
		}
	}
}

func TestExternalPlayURLResolved(t *testing.T) {
	h := testApp(t)
	body := get(t, h, "/games/jumping-jack", false).Body.String()
	if !strings.Contains(body, "https://play.example.test") {
		t.Error("expected configured play URL in game page")
	}
}

func TestLoaderOnlyOnHome(t *testing.T) {
	h := testApp(t)
	if !strings.Contains(get(t, h, "/", false).Body.String(), `id="zx-loader"`) {
		t.Error("home should render loader")
	}
	if strings.Contains(get(t, h, "/games", false).Body.String(), `id="zx-loader"`) {
		t.Error("games page should not render loader")
	}
}

func TestHTMXReturnsPartial(t *testing.T) {
	h := testApp(t)
	body := get(t, h, "/games?filter=puzzle", true).Body.String()
	if strings.Contains(body, "<!DOCTYPE html>") {
		t.Error("HX request should not return full document")
	}
	if !strings.Contains(body, `id="catalog"`) {
		t.Error("HX request should return catalog partial")
	}
}

func TestCanonicalAndSecurityContent(t *testing.T) {
	h := testApp(t)
	body := get(t, h, "/", false).Body.String()
	if !strings.Contains(body, `<link rel="canonical" href="https://example.test/">`) {
		t.Error("missing canonical")
	}
}

func TestSitemapExcludesNothingPublished(t *testing.T) {
	h := testApp(t)
	body := get(t, h, "/sitemap.xml", false).Body.String()
	for _, want := range []string{"/games/jumping-jack", "/games/xeno", "/blog/post"} {
		if !strings.Contains(body, want) {
			t.Errorf("sitemap missing %s", want)
		}
	}
}
