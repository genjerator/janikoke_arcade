// Package seo builds sitemap.xml, robots.txt and JSON-LD structured data.
// JSON-LD is produced with encoding/json so that <, > and & are escaped to
// their \u forms, which is safe to embed directly inside a <script> element.
package seo

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/janikoke/arcade/internal/blog"
	"github.com/janikoke/arcade/internal/config"
	"github.com/janikoke/arcade/internal/games"
	"github.com/janikoke/arcade/internal/view"
)

// --- Sitemap ---------------------------------------------------------------

type urlset struct {
	XMLName xml.Name `xml:"urlset"`
	Xmlns   string   `xml:"xmlns,attr"`
	URLs    []sitemapURL
}

type sitemapURL struct {
	XMLName xml.Name `xml:"url"`
	Loc     string   `xml:"loc"`
	LastMod string   `xml:"lastmod,omitempty"`
	Changes string   `xml:"changefreq,omitempty"`
	Prio    string   `xml:"priority,omitempty"`
}

// WriteSitemap writes sitemap.xml covering all public, indexable URLs.
func WriteSitemap(w http.ResponseWriter, cfg *config.Config, cat *games.Catalog, store *blog.Store) error {
	site := view.Site{URL: cfg.SiteURL}
	set := urlset{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9"}

	add := func(path, lastmod, freq, prio string) {
		set.URLs = append(set.URLs, sitemapURL{Loc: site.Abs(path), LastMod: lastmod, Changes: freq, Prio: prio})
	}

	today := time.Now().Format("2006-01-02")
	add("/", today, "daily", "1.0")
	add("/games", today, "weekly", "0.9")
	add("/blog", today, "weekly", "0.8")
	add("/about", "", "monthly", "0.5")
	add("/contact", "", "monthly", "0.4")

	for _, g := range cat.All() {
		add("/games/"+g.Slug, g.PublishedDate, "monthly", "0.7")
	}
	for _, p := range store.Published() {
		add("/blog/"+p.Slug, p.ISODate(), "monthly", "0.6")
	}

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	if _, err := w.Write([]byte(xml.Header)); err != nil {
		return err
	}
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	return enc.Encode(set)
}

// --- Robots ----------------------------------------------------------------

// WriteRobots writes a robots.txt that allows crawling and links the sitemap.
func WriteRobots(w http.ResponseWriter, cfg *config.Config) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	site := view.Site{URL: cfg.SiteURL}
	body := "User-agent: *\n" +
		"Allow: /\n\n" +
		"Sitemap: " + site.Abs("/sitemap.xml") + "\n" +
		"# AI/LLM guide: " + site.Abs("/llms.txt") + "\n"
	_, _ = w.Write([]byte(body))
}

// --- llms.txt --------------------------------------------------------------

// WriteLLMs writes an llms.txt (see llmstxt.org): a curated, Markdown overview
// of the site for AI assistants and LLM crawlers, with absolute links to the
// games and articles. It is generated from the live catalog so it stays in sync.
func WriteLLMs(w http.ResponseWriter, cfg *config.Config, cat *games.Catalog, store *blog.Store) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	site := view.Site{Name: cfg.SiteName, URL: cfg.SiteURL}

	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", site.Name)
	fmt.Fprintf(&b, "> %s is a reborn 1980s arcade on the modern web. Classic 8-bit games are rebuilt to play instantly in the browser — free, no downloads, no tape to load.\n\n", site.Name)
	b.WriteString("Site: ")
	b.WriteString(site.URL)
	b.WriteString("\n\n")

	b.WriteString("## Games\n\n")
	for _, g := range cat.All() {
		state := "playable now, free in the browser"
		switch {
		case g.IsPreview():
			state = "work-in-progress preview"
		case !g.IsAvailable():
			state = "coming soon"
		}
		desc := g.SEODescription()
		fmt.Fprintf(&b, "- [%s](%s): %s %s (%s, %s", g.Title, site.Abs("/games/"+g.Slug), desc, "— "+state+".", g.Genre, g.Platform)
		if g.ReleaseYear > 0 {
			fmt.Fprintf(&b, ", %d", g.ReleaseYear)
		}
		b.WriteString(")\n")
	}

	if posts := store.Published(); len(posts) > 0 {
		b.WriteString("\n## Blog\n\n")
		for _, p := range posts {
			fmt.Fprintf(&b, "- [%s](%s): %s\n", p.Title, site.Abs("/blog/"+p.Slug), p.Description)
		}
	}

	b.WriteString("\n## More\n\n")
	fmt.Fprintf(&b, "- [About](%s): what %s is and why it was built.\n", site.Abs("/about"), site.Name)
	fmt.Fprintf(&b, "- [Sitemap](%s): every indexable page.\n", site.Abs("/sitemap.xml"))

	_, _ = w.Write([]byte(b.String()))
}

// --- IndexNow --------------------------------------------------------------

// PublicURLs returns every public, indexable absolute URL — the same set the
// sitemap lists: the static pages, each game page and each published post.
func PublicURLs(cfg *config.Config, cat *games.Catalog, store *blog.Store) []string {
	site := view.Site{URL: cfg.SiteURL}
	urls := []string{
		site.Abs("/"),
		site.Abs("/games"),
		site.Abs("/blog"),
		site.Abs("/about"),
		site.Abs("/contact"),
	}
	for _, g := range cat.All() {
		urls = append(urls, site.Abs("/games/"+g.Slug))
	}
	for _, p := range store.Published() {
		urls = append(urls, site.Abs("/blog/"+p.Slug))
	}
	return urls
}

// SubmitIndexNow notifies IndexNow-participating engines (Bing, Yandex, Seznam,
// Naver) of every public URL. Best-effort and fire-and-forget: any failure is
// logged, never fatal. No-op when no key is configured.
func SubmitIndexNow(ctx context.Context, cfg *config.Config, cat *games.Catalog, store *blog.Store, log *slog.Logger) {
	if cfg.IndexNowKey == "" {
		return
	}
	site := view.Site{URL: cfg.SiteURL}
	host := strings.TrimPrefix(strings.TrimPrefix(cfg.SiteURL, "https://"), "http://")
	urls := PublicURLs(cfg, cat, store)
	body, err := json.Marshal(map[string]any{
		"host":        host,
		"key":         cfg.IndexNowKey,
		"keyLocation": site.Abs("/" + cfg.IndexNowKey + ".txt"),
		"urlList":     urls,
	})
	if err != nil {
		log.Error("indexnow: marshal", "error", err)
		return
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.indexnow.org/indexnow", bytes.NewReader(body))
	if err != nil {
		log.Error("indexnow: request", "error", err)
		return
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Error("indexnow: submit", "error", err)
		return
	}
	defer func() { _ = resp.Body.Close() }()
	log.Info("indexnow: submitted", "urls", len(urls), "status", resp.StatusCode)
}

// --- JSON-LD ---------------------------------------------------------------

func marshal(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// WebSiteLD returns the site-level WebSite JSON-LD.
func WebSiteLD(site view.Site) string {
	return marshal(map[string]any{
		"@context": "https://schema.org",
		"@type":    "WebSite",
		"name":     site.Name,
		"url":      site.URL,
	})
}

// OrganizationLD returns the publisher Organization JSON-LD.
func OrganizationLD(site view.Site) string {
	org := map[string]any{
		"@context": "https://schema.org",
		"@type":    "Organization",
		"name":     site.Name,
		"url":      site.URL,
	}
	if links := site.SocialList(); len(links) > 0 {
		var sameAs []string
		for _, l := range links {
			sameAs = append(sameAs, l.URL)
		}
		org["sameAs"] = sameAs
	}
	return marshal(org)
}

// VideoGameLD returns VideoGame JSON-LD for a game page. Playable games are
// described as free, single-player and browser-based, with a PlayGameAction, so
// search engines can present a rich "play online" result.
func VideoGameLD(site view.Site, g games.Game) string {
	data := map[string]any{
		"@context":            "https://schema.org",
		"@type":               "VideoGame",
		"name":                g.Title,
		"description":         g.SEODescription(),
		"url":                 site.Abs("/games/" + g.Slug),
		"genre":               g.Genre,
		"gamePlatform":        []string{g.Platform, "Web browser"},
		"operatingSystem":     "Web browser",
		"applicationCategory": "GameApplication",
		"playMode":            "SinglePlayer",
		"inLanguage":          "en",
	}
	if g.Thumbnail != "" {
		data["image"] = site.Abs(g.Thumbnail)
	}
	if g.ReleaseYear > 0 {
		data["datePublished"] = strconv.Itoa(g.ReleaseYear)
	}
	if g.Playable() && g.ExternalURL != "" {
		target := g.ExternalURL
		if !strings.HasPrefix(target, "http") {
			target = site.Abs(target)
		}
		data["offers"] = map[string]any{
			"@type":         "Offer",
			"price":         "0",
			"priceCurrency": "USD",
			"availability":  "https://schema.org/InStock",
		}
		data["potentialAction"] = map[string]any{
			"@type":  "PlayGameAction",
			"target": target,
		}
	}
	return marshal(data)
}

// ArticleLD returns BlogPosting JSON-LD for an article page.
func ArticleLD(site view.Site, p blog.Post) string {
	data := map[string]any{
		"@context":         "https://schema.org",
		"@type":            "BlogPosting",
		"headline":         p.Title,
		"description":      p.Description,
		"url":              site.Abs("/blog/" + p.Slug),
		"mainEntityOfPage": site.Abs("/blog/" + p.Slug),
		"publisher": map[string]any{
			"@type": "Organization",
			"name":  site.Name,
		},
	}
	if !p.Date.IsZero() {
		data["datePublished"] = p.ISODate()
		data["dateModified"] = p.ISODate()
	}
	if p.Author != "" {
		data["author"] = map[string]any{"@type": "Organization", "name": p.Author}
	}
	if p.Image != "" {
		data["image"] = site.Abs(p.Image)
	}
	return marshal(data)
}

// BreadcrumbLD returns BreadcrumbList JSON-LD from label/path pairs.
func BreadcrumbLD(site view.Site, items [][2]string) string {
	var list []map[string]any
	for i, it := range items {
		list = append(list, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     it[0],
			"item":     site.Abs(it[1]),
		})
	}
	return marshal(map[string]any{
		"@context":        "https://schema.org",
		"@type":           "BreadcrumbList",
		"itemListElement": list,
	})
}
