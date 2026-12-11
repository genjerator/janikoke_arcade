// Package seo builds sitemap.xml, robots.txt and JSON-LD structured data.
// JSON-LD is produced with encoding/json so that <, > and & are escaped to
// their \u forms, which is safe to embed directly inside a <script> element.
package seo

import (
	"encoding/json"
	"encoding/xml"
	"net/http"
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
		"Sitemap: " + site.Abs("/sitemap.xml") + "\n"
	_, _ = w.Write([]byte(body))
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

// VideoGameLD returns VideoGame JSON-LD for a game page.
func VideoGameLD(site view.Site, g games.Game) string {
	data := map[string]any{
		"@context":            "https://schema.org",
		"@type":               "VideoGame",
		"name":                g.Title,
		"description":         g.ShortDescription,
		"url":                 site.Abs("/games/" + g.Slug),
		"genre":               g.Genre,
		"gamePlatform":        g.Platform,
		"applicationCategory": "Game",
	}
	if g.Thumbnail != "" {
		data["image"] = site.Abs(g.Thumbnail)
	}
	if g.ReleaseYear > 0 {
		data["datePublished"] = g.ReleaseYear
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
