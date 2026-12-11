package view

// Filter is one option in the games catalog filter bar.
type Filter struct {
	Key   string // query value, e.g. "puzzle"
	Label string // display label
}

// GameFilters returns the standard catalog filter set, in display order.
// Kept lean while the catalog is small; genre filters can be re-added here as
// the collection grows (the handler already supports genre matching).
func GameFilters() []Filter {
	return []Filter{
		{Key: "all", Label: "All games"},
		{Key: "available", Label: "Available"},
		{Key: "coming-soon", Label: "Coming soon"},
	}
}

// NormalizeFilter returns a known filter key, defaulting to "all".
func NormalizeFilter(key string) string {
	for _, f := range GameFilters() {
		if f.Key == key {
			return key
		}
	}
	return "all"
}
