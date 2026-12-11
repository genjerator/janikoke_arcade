package view

// SocialEntry is a single configured social link, ready for display.
type SocialEntry struct {
	Kind  string // github, x, mastodon, discord, youtube, itch
	Label string
	URL   string
}

// SocialList returns only the social links that have been configured.
func (s Site) SocialList() []SocialEntry {
	raw := []SocialEntry{
		{"github", "GitHub", s.Social.GitHub},
		{"x", "X", s.Social.X},
		{"mastodon", "Mastodon", s.Social.Mastodon},
		{"discord", "Discord", s.Social.Discord},
		{"youtube", "YouTube", s.Social.YouTube},
		{"itch", "itch.io", s.Social.Itch},
	}
	out := make([]SocialEntry, 0, len(raw))
	for _, e := range raw {
		if e.URL != "" {
			out = append(out, e)
		}
	}
	return out
}
