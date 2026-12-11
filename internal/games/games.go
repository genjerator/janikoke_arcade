// Package games provides the data-driven game catalog. Games are loaded once
// at startup from a JSON file so that adding a game never requires a new
// template or handler — the same reusable game page renders every entry.
package games

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

// Status describes whether a game can be played yet.
type Status string

const (
	// StatusAvailable means the game is playable now via ExternalURL.
	StatusAvailable Status = "available"
	// StatusPreview marks a work-in-progress game: not finished, but you can
	// still open ExternalURL to try the current build/design.
	StatusPreview Status = "preview"
	// StatusComingSoon marks a clearly-unavailable placeholder entry.
	StatusComingSoon Status = "coming-soon"
)

// Game is the reusable model backing every game page and catalog card.
type Game struct {
	ID               string    `json:"id"`
	Title            string    `json:"title"`
	Slug             string    `json:"slug"`
	Description      string    `json:"description"`
	ShortDescription string    `json:"shortDescription"`
	Thumbnail        string    `json:"thumbnail"`
	Screenshots      []string  `json:"screenshots"`
	Genre            string    `json:"genre"`
	Platform         string    `json:"platform"`
	ReleaseYear      int       `json:"releaseYear"`
	Instructions     string    `json:"instructions"`
	Controls         []Control `json:"controls"`
	ExternalURL      string    `json:"externalUrl"`
	Status           Status    `json:"status"`
	Featured         bool      `json:"featured"`
	PublishedDate    string    `json:"publishedDate"` // ISO date (YYYY-MM-DD)

	// MetaTitle and MetaDescription are optional SEO overrides for the game's
	// own page. MetaTitle, when set, is the full <title> (and OG/Twitter title)
	// so it can be tuned for a target search query; otherwise the title falls
	// back to "<Title> — <SiteName>". MetaDescription likewise overrides the
	// meta description, falling back to ShortDescription.
	MetaTitle       string `json:"metaTitle,omitempty"`
	MetaDescription string `json:"metaDescription,omitempty"`
}

// SEOTitle returns the full page <title>: the MetaTitle override if present,
// otherwise "<Title> — <siteName>".
func (g Game) SEOTitle(siteName string) string {
	if g.MetaTitle != "" {
		return g.MetaTitle
	}
	return g.Title + " — " + siteName
}

// SEODescription returns the meta description: MetaDescription if set, else the
// game's short description.
func (g Game) SEODescription() string {
	if g.MetaDescription != "" {
		return g.MetaDescription
	}
	return g.ShortDescription
}

// Control is a single key/action pairing shown on a game page.
type Control struct {
	Key    string `json:"key"`
	Action string `json:"action"`
}

// IsAvailable reports whether the game is a finished, playable release.
func (g Game) IsAvailable() bool { return g.Status == StatusAvailable }

// IsPreview reports whether the game is an unfinished work-in-progress that can
// still be opened to try the current build.
func (g Game) IsPreview() bool { return g.Status == StatusPreview }

// Playable reports whether a card should link out to the game — either a
// finished release or a work-in-progress preview — and has somewhere to link.
func (g Game) Playable() bool {
	return (g.IsAvailable() || g.IsPreview()) && g.ExternalURL != ""
}

// StatusLabel returns a human label for the game's status.
func (g Game) StatusLabel() string {
	switch g.Status {
	case StatusAvailable:
		return "AVAILABLE"
	case StatusPreview:
		return "WORK IN PROGRESS"
	default:
		return "COMING SOON"
	}
}

// CTALabel returns the play-button text. Cabal is still in development, so it
// invites a peek at the work-in-progress rather than promising a finished game;
// other games use the given fallback label.
func (g Game) CTALabel(fallback string) string {
	if g.ID == "cabal" {
		return "SNEAK A PEEK"
	}
	return fallback
}

// Catalog is an in-memory, read-only collection of games with lookups.
type Catalog struct {
	all    []Game
	bySlug map[string]Game
}

// Load reads and validates the catalog from the given fs path.
func Load(fsys fs.FS, path string) (*Catalog, error) {
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, fmt.Errorf("games: read %s: %w", path, err)
	}
	var raw []Game
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("games: parse %s: %w", path, err)
	}
	return New(raw)
}

// New builds a Catalog from an in-memory slice, validating slugs/status.
func New(raw []Game) (*Catalog, error) {
	c := &Catalog{bySlug: make(map[string]Game, len(raw))}
	for i, g := range raw {
		if g.Slug == "" {
			return nil, fmt.Errorf("games: entry %d (%q) has empty slug", i, g.Title)
		}
		if _, dup := c.bySlug[g.Slug]; dup {
			return nil, fmt.Errorf("games: duplicate slug %q", g.Slug)
		}
		if g.Status == "" {
			g.Status = StatusComingSoon
		}
		c.bySlug[g.Slug] = g
		c.all = append(c.all, g)
	}
	// Stable ordering: featured first, then newest publish date, then title.
	sort.SliceStable(c.all, func(i, j int) bool {
		a, b := c.all[i], c.all[j]
		if a.Featured != b.Featured {
			return a.Featured
		}
		if a.PublishedDate != b.PublishedDate {
			return a.PublishedDate > b.PublishedDate
		}
		return a.Title < b.Title
	})
	return c, nil
}

// All returns every game in display order.
func (c *Catalog) All() []Game { return append([]Game(nil), c.all...) }

// Get returns a game by slug.
func (c *Catalog) Get(slug string) (Game, bool) {
	g, ok := c.bySlug[slug]
	return g, ok
}

// Available returns only playable games, in display order.
func (c *Catalog) Available() []Game {
	return c.filter(func(g Game) bool { return g.IsAvailable() })
}

// Featured returns games flagged as featured, in display order.
func (c *Catalog) Featured() []Game {
	return c.filter(func(g Game) bool { return g.Featured })
}

// ComingSoon returns placeholder entries (not previews), in display order.
func (c *Catalog) ComingSoon() []Game {
	return c.filter(func(g Game) bool { return g.Status == StatusComingSoon })
}

// Recent returns up to n games by publish date (newest first).
func (c *Catalog) Recent(n int) []Game {
	out := append([]Game(nil), c.all...)
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].PublishedDate > out[j].PublishedDate
	})
	if n > 0 && len(out) > n {
		out = out[:n]
	}
	return out
}

// Related returns up to n other games sharing the given game's genre,
// falling back to any other games to fill the slots.
func (c *Catalog) Related(slug string, n int) []Game {
	base, ok := c.Get(slug)
	if !ok {
		return nil
	}
	var sameGenre, others []Game
	for _, g := range c.all {
		if g.Slug == slug {
			continue
		}
		if strings.EqualFold(g.Genre, base.Genre) {
			sameGenre = append(sameGenre, g)
		} else {
			others = append(others, g)
		}
	}
	out := append(sameGenre, others...)
	if n > 0 && len(out) > n {
		out = out[:n]
	}
	return out
}

// Genres returns the distinct genres present, for filter UIs.
func (c *Catalog) Genres() []string {
	seen := map[string]bool{}
	var out []string
	for _, g := range c.all {
		key := strings.ToLower(g.Genre)
		if g.Genre != "" && !seen[key] {
			seen[key] = true
			out = append(out, g.Genre)
		}
	}
	sort.Strings(out)
	return out
}

func (c *Catalog) filter(keep func(Game) bool) []Game {
	var out []Game
	for _, g := range c.all {
		if keep(g) {
			out = append(out, g)
		}
	}
	return out
}
