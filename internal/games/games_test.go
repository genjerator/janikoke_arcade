package games

import (
	"testing"
	"testing/fstest"
)

const sampleJSON = `[
  {"id":"a","title":"Alpha","slug":"alpha","genre":"Platform","status":"available","featured":true,"publishedDate":"2026-01-02"},
  {"id":"b","title":"Beta","slug":"beta","genre":"Puzzle","status":"coming-soon","publishedDate":"2026-03-01"},
  {"id":"c","title":"Gamma","slug":"gamma","genre":"Platform","status":"coming-soon","publishedDate":"2026-02-01"}
]`

func loadSample(t *testing.T) *Catalog {
	t.Helper()
	fsys := fstest.MapFS{"data/games.json": {Data: []byte(sampleJSON)}}
	c, err := Load(fsys, "data/games.json")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return c
}

func TestLoadAndOrdering(t *testing.T) {
	c := loadSample(t)
	all := c.All()
	if len(all) != 3 {
		t.Fatalf("want 3 games, got %d", len(all))
	}
	// Featured must sort first.
	if all[0].Slug != "alpha" {
		t.Errorf("featured game should be first, got %q", all[0].Slug)
	}
}

func TestFilters(t *testing.T) {
	c := loadSample(t)
	if got := len(c.Available()); got != 1 {
		t.Errorf("available: want 1, got %d", got)
	}
	if got := len(c.ComingSoon()); got != 2 {
		t.Errorf("coming soon: want 2, got %d", got)
	}
	if got := len(c.Featured()); got != 1 {
		t.Errorf("featured: want 1, got %d", got)
	}
}

func TestGet(t *testing.T) {
	c := loadSample(t)
	if _, ok := c.Get("beta"); !ok {
		t.Error("expected to find beta")
	}
	if _, ok := c.Get("missing"); ok {
		t.Error("did not expect to find missing")
	}
}

func TestRelatedPrefersGenre(t *testing.T) {
	c := loadSample(t)
	rel := c.Related("alpha", 3)
	if len(rel) == 0 {
		t.Fatal("expected related games")
	}
	// alpha is Platform; gamma (Platform) should come before beta (Puzzle).
	if rel[0].Slug != "gamma" {
		t.Errorf("want same-genre game first, got %q", rel[0].Slug)
	}
}

func TestRecent(t *testing.T) {
	c := loadSample(t)
	r := c.Recent(2)
	if len(r) != 2 {
		t.Fatalf("want 2, got %d", len(r))
	}
	if r[0].Slug != "beta" { // newest publishedDate 2026-03-01
		t.Errorf("want beta newest, got %q", r[0].Slug)
	}
}

func TestValidation(t *testing.T) {
	if _, err := New([]Game{{Title: "x"}}); err == nil {
		t.Error("expected error for empty slug")
	}
	dup := []Game{{Slug: "s", Title: "a"}, {Slug: "s", Title: "b"}}
	if _, err := New(dup); err == nil {
		t.Error("expected error for duplicate slug")
	}
}

func TestStatusLabel(t *testing.T) {
	avail := Game{Status: StatusAvailable}
	if !avail.IsAvailable() || avail.StatusLabel() != "AVAILABLE" {
		t.Error("available game mislabelled")
	}
	soon := Game{Status: StatusComingSoon}
	if soon.IsAvailable() || soon.StatusLabel() != "COMING SOON" {
		t.Error("coming-soon game mislabelled")
	}
}
