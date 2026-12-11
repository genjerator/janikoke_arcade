// Package view holds the plain data structures passed into templ templates:
// site-wide branding (built once from config) and per-page SEO metadata.
// Keeping these here lets the templ packages share types without importing
// handlers.
package view

import (
	"strings"

	"github.com/janikoke/arcade/internal/config"
)

// Site carries branding and footer data shared by every page.
type Site struct {
	Name         string
	URL          string // canonical origin, no trailing slash
	Tagline      string
	Year         int
	Social       config.SocialLinks
	HasContact   bool
	ContactEmail string
	AnalyticsID  string // GA4 measurement ID; empty disables analytics
	BingVerify   string // Bing Webmaster "msvalidate.01" token; empty = omitted
	GoogleVerify string // Google Search Console token; empty = omitted
}

// NewSite builds the site view-model from config.
func NewSite(cfg *config.Config, year int) Site {
	return Site{
		Name:         cfg.SiteName,
		URL:          cfg.SiteURL,
		Tagline:      cfg.SiteTagline,
		Year:         year,
		Social:       cfg.Social,
		HasContact:   cfg.HasContact(),
		ContactEmail: cfg.ContactEmail,
		AnalyticsID:  cfg.AnalyticsID,
		BingVerify:   cfg.BingVerification,
		GoogleVerify: cfg.GoogleVerification,
	}
}

// Abs turns a path (or already-absolute URL) into an absolute URL using the
// site origin. Empty input yields an empty string.
func (s Site) Abs(pathOrURL string) string {
	if pathOrURL == "" {
		return ""
	}
	if strings.HasPrefix(pathOrURL, "http://") || strings.HasPrefix(pathOrURL, "https://") {
		return pathOrURL
	}
	if !strings.HasPrefix(pathOrURL, "/") {
		pathOrURL = "/" + pathOrURL
	}
	return s.URL + pathOrURL
}

// Meta is the per-page SEO and layout metadata.
type Meta struct {
	Title          string   // full <title> text (already includes site name)
	Description    string   // meta description
	Path           string   // request path, for canonical URL and active nav
	OGType         string   // "website" or "article"
	OGImage        string   // path or absolute URL to the social share image
	Robots         string   // e.g. "noindex, nofollow"; empty = default indexable
	StructuredData []string // raw JSON-LD documents to embed
	ShowLoader     bool     // whether to render the ZX loading screen overlay
}

// NavItem is a single primary navigation entry.
type NavItem struct {
	Label string
	Href  string
}

// Nav returns the primary navigation items.
func Nav() []NavItem {
	return []NavItem{
		{Label: "Home", Href: "/"},
		{Label: "Games", Href: "/games"},
		// {Label: "Blog", Href: "/blog"}, // hidden for now
		{Label: "About", Href: "/about"},
	}
}

// IsActive reports whether nav item href matches the current path.
func IsActive(href, path string) bool {
	if href == "/" {
		return path == "/"
	}
	return path == href || strings.HasPrefix(path, href+"/")
}
