// Package config loads application settings from environment variables with
// sensible defaults. The portal is intended to run without a database, so all
// deployment-specific values (public URL, external game locations, contact and
// social details) are supplied here.
package config

import (
	"os"
	"strconv"
	"strings"
)

// Config holds all runtime settings for the portal.
type Config struct {
	// Addr is the TCP address the HTTP server listens on, e.g. ":8080".
	Addr string

	// SiteURL is the canonical public origin, used for canonical links,
	// sitemap entries and Open Graph metadata. No trailing slash.
	SiteURL string

	// SiteName and SiteTagline brand the portal across pages and metadata.
	SiteName    string
	SiteTagline string

	// JumpingJackURL is the external location of the playable Jumping Jack
	// game (the Meteor.js application). It is never embedded; it is linked to.
	JumpingJackURL string

	// CabalDir, when set, overrides the embedded Cabal (Commando Siege) build
	// with a directory on disk, served at /cabal — handy for local dev against a
	// fresh game build. Left empty (the norm, including production), the portal
	// serves the build embedded under cabal/.
	CabalDir string

	// AnalyticsID is a Google Analytics 4 measurement ID (e.g. "G-XXXXXXXXXX").
	// Empty (the default, including dev) disables analytics entirely: no GA
	// script is loaded and the CSP stays locked to same-origin.
	AnalyticsID string

	// Search-engine ownership verification tokens. Each, when set, renders the
	// corresponding <meta> in the document head. BingVerification is the content
	// of Bing Webmaster Tools' "msvalidate.01" tag; GoogleVerification is the
	// Google Search Console "google-site-verification" tag. Empty = not rendered.
	BingVerification   string
	GoogleVerification string

	// IndexNowKey enables the IndexNow protocol (Bing, Yandex, Seznam, Naver).
	// When set, the portal serves the ownership key at /<key>.txt and, on
	// startup in production, submits every public URL so changes are picked up
	// fast. Generate one with: openssl rand -hex 16. Empty = disabled.
	IndexNowKey string

	// Contact details. Empty values are rendered as "not yet published"
	// rather than invented. Nothing here is fabricated by default.
	ContactEmail string

	// Social links. Any left empty is simply omitted from the UI.
	Social SocialLinks

	// Env is "development" or "production"; affects a few cosmetic defaults.
	Env string
}

// SocialLinks groups optional external profile URLs.
type SocialLinks struct {
	GitHub   string
	X        string
	Mastodon string
	Discord  string
	YouTube  string
	Itch     string
}

// Load reads configuration from the environment, applying defaults.
func Load() *Config {
	c := &Config{
		Addr:               ":" + getenv("PORT", "8080"),
		SiteURL:            strings.TrimRight(getenv("SITE_URL", "https://janikoke.com"), "/"),
		SiteName:           getenv("SITE_NAME", "Janikoke Arcade"),
		SiteTagline:        getenv("SITE_TAGLINE", "Insert coin? No. Just play."),
		JumpingJackURL:     getenv("JUMPING_JACK_URL", "https://play.janikoke.com"),
		CabalDir:           getenv("CABAL_DIR", ""),
		AnalyticsID:        getenv("GA_MEASUREMENT_ID", ""),
		BingVerification:   getenv("BING_SITE_VERIFICATION", ""),
		GoogleVerification: getenv("GOOGLE_SITE_VERIFICATION", ""),
		IndexNowKey:        getenv("INDEXNOW_KEY", ""),
		ContactEmail:       getenv("CONTACT_EMAIL", ""),
		Env:                getenv("APP_ENV", "development"),
		Social: SocialLinks{
			GitHub:   getenv("SOCIAL_GITHUB", ""),
			X:        getenv("SOCIAL_X", ""),
			Mastodon: getenv("SOCIAL_MASTODON", ""),
			Discord:  getenv("SOCIAL_DISCORD", ""),
			YouTube:  getenv("SOCIAL_YOUTUBE", ""),
			Itch:     getenv("SOCIAL_ITCH", ""),
		},
	}
	return c
}

// HasContact reports whether any contact channel has been configured.
func (c *Config) HasContact() bool {
	s := c.Social
	return c.ContactEmail != "" || s.GitHub != "" || s.X != "" ||
		s.Mastodon != "" || s.Discord != "" || s.YouTube != "" || s.Itch != ""
}

// IsProduction reports whether the app runs in production mode.
func (c *Config) IsProduction() bool {
	return strings.EqualFold(c.Env, "production")
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return v
	}
	return fallback
}

// getenvInt is kept for future numeric settings (e.g. cache TTLs).
func getenvInt(key string, fallback int) int { //nolint:unused
	if v, ok := os.LookupEnv(key); ok {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
	}
	return fallback
}
