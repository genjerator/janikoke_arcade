// Package blog loads Markdown articles (with YAML front matter) from the
// content directory, renders them to HTML, and exposes listing/lookup helpers.
// Draft articles are parsed but never exposed through the public accessors.
package blog

import (
	"bytes"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	meta "github.com/yuin/goldmark-meta"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

// Post is a single rendered blog article.
type Post struct {
	Title       string
	Slug        string
	Description string
	Date        time.Time
	Author      string
	Category    string
	Tags        []string
	Image       string
	Draft       bool
	HTML        string // rendered article body
	ReadingMins int    // estimated reading time in minutes
}

// DateLabel renders the publication date for display.
func (p Post) DateLabel() string {
	if p.Date.IsZero() {
		return ""
	}
	return p.Date.Format("2 January 2006")
}

// ISODate renders the publication date for machine-readable metadata.
func (p Post) ISODate() string {
	if p.Date.IsZero() {
		return ""
	}
	return p.Date.Format("2006-01-02")
}

// Store is an in-memory, read-only set of published posts.
type Store struct {
	published []Post
	bySlug    map[string]Post
}

var (
	wordRe = regexp.MustCompile(`[\p{L}\p{N}]+`)
)

// Load parses every .md file under dir in fsys, skipping drafts for the public
// accessors (they remain unreachable rather than returning 200).
func Load(fsys fs.FS, dir string) (*Store, error) {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM, meta.Meta),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(html.WithUnsafe()), // allow raw HTML/images in trusted, repo-authored content
	)

	s := &Store{bySlug: map[string]Post{}}
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, fmt.Errorf("blog: read dir %s: %w", dir, err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			continue
		}
		full := path.Join(dir, e.Name())
		src, err := fs.ReadFile(fsys, full)
		if err != nil {
			return nil, fmt.Errorf("blog: read %s: %w", full, err)
		}
		post, err := parse(md, src, strings.TrimSuffix(e.Name(), path.Ext(e.Name())))
		if err != nil {
			return nil, fmt.Errorf("blog: parse %s: %w", full, err)
		}
		if post.Draft {
			continue // drafts are never publicly accessible
		}
		if _, dup := s.bySlug[post.Slug]; dup {
			return nil, fmt.Errorf("blog: duplicate slug %q", post.Slug)
		}
		s.bySlug[post.Slug] = post
		s.published = append(s.published, post)
	}
	sort.SliceStable(s.published, func(i, j int) bool {
		return s.published[i].Date.After(s.published[j].Date)
	})
	return s, nil
}

func parse(md goldmark.Markdown, src []byte, fileSlug string) (Post, error) {
	var buf bytes.Buffer
	ctx := parser.NewContext()
	if err := md.Convert(src, &buf, parser.WithContext(ctx)); err != nil {
		return Post{}, err
	}
	m := meta.Get(ctx)

	p := Post{
		Title:       metaString(m, "title"),
		Slug:        orDefault(metaString(m, "slug"), fileSlug),
		Description: metaString(m, "description"),
		Author:      metaString(m, "author"),
		Category:    metaString(m, "category"),
		Image:       metaString(m, "image"),
		Tags:        metaStrings(m, "tags"),
		Draft:       metaBool(m, "draft"),
		HTML:        buf.String(),
	}
	if p.Title == "" {
		return Post{}, fmt.Errorf("missing title in front matter")
	}
	if ds := metaString(m, "date"); ds != "" {
		t, err := parseDate(ds)
		if err != nil {
			return Post{}, fmt.Errorf("invalid date %q: %w", ds, err)
		}
		p.Date = t
	}
	p.ReadingMins = readingMinutes(src)
	return p, nil
}

// Published returns all non-draft posts, newest first.
func (s *Store) Published() []Post { return append([]Post(nil), s.published...) }

// Latest returns up to n published posts, newest first.
func (s *Store) Latest(n int) []Post {
	out := s.Published()
	if n > 0 && len(out) > n {
		out = out[:n]
	}
	return out
}

// Get returns a published post by slug. Drafts are never returned.
func (s *Store) Get(slug string) (Post, bool) {
	p, ok := s.bySlug[slug]
	return p, ok
}

// Related returns up to n other published posts sharing a tag or category,
// padded with the most recent posts if needed.
func (s *Store) Related(slug string, n int) []Post {
	base, ok := s.Get(slug)
	if !ok {
		return nil
	}
	tagset := map[string]bool{}
	for _, t := range base.Tags {
		tagset[strings.ToLower(t)] = true
	}
	var matched, rest []Post
	for _, p := range s.published {
		if p.Slug == slug {
			continue
		}
		hit := strings.EqualFold(p.Category, base.Category) && base.Category != ""
		for _, t := range p.Tags {
			if tagset[strings.ToLower(t)] {
				hit = true
				break
			}
		}
		if hit {
			matched = append(matched, p)
		} else {
			rest = append(rest, p)
		}
	}
	out := append(matched, rest...)
	if n > 0 && len(out) > n {
		out = out[:n]
	}
	return out
}

func readingMinutes(src []byte) int {
	words := len(wordRe.FindAll(src, -1))
	mins := words / 200 // ~200 wpm
	if mins < 1 {
		mins = 1
	}
	return mins
}

func parseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"2006-01-02", time.RFC3339, "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognised date format")
}

func orDefault(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}

func metaString(m map[string]any, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func metaBool(m map[string]any, key string) bool {
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
		if s, ok := v.(string); ok {
			return strings.EqualFold(s, "true")
		}
	}
	return false
}

func metaStrings(m map[string]any, key string) []string {
	v, ok := m[key]
	if !ok {
		return nil
	}
	switch t := v.(type) {
	case []any:
		out := make([]string, 0, len(t))
		for _, e := range t {
			if s, ok := e.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
		return out
	case string:
		parts := strings.Split(t, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
		return out
	}
	return nil
}
