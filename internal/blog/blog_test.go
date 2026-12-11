package blog

import (
	"strings"
	"testing"
	"testing/fstest"
)

const publishedMD = `---
title: "Hello World"
slug: "hello-world"
description: "A test article."
date: "2026-05-01"
author: "Tester"
category: "Engineering"
tags: ["Go", "Testing"]
draft: false
---

# Heading

Some **body** text with a [link](https://example.com).
`

const draftMD = `---
title: "Secret Draft"
slug: "secret-draft"
date: "2026-06-01"
draft: true
---

Not for public eyes.
`

const olderMD = `---
title: "Older Post"
slug: "older-post"
date: "2026-01-01"
category: "Engineering"
tags: ["Go"]
---

Older content.
`

func loadStore(t *testing.T) *Store {
	t.Helper()
	fsys := fstest.MapFS{
		"content/blog/hello-world.md":  {Data: []byte(publishedMD)},
		"content/blog/secret-draft.md": {Data: []byte(draftMD)},
		"content/blog/older-post.md":   {Data: []byte(olderMD)},
	}
	s, err := Load(fsys, "content/blog")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return s
}

func TestDraftsExcluded(t *testing.T) {
	s := loadStore(t)
	if len(s.Published()) != 2 {
		t.Fatalf("want 2 published, got %d", len(s.Published()))
	}
	if _, ok := s.Get("secret-draft"); ok {
		t.Error("draft must not be retrievable")
	}
}

func TestOrderingNewestFirst(t *testing.T) {
	s := loadStore(t)
	posts := s.Published()
	if posts[0].Slug != "hello-world" {
		t.Errorf("newest first expected hello-world, got %q", posts[0].Slug)
	}
}

func TestFrontMatterAndRender(t *testing.T) {
	s := loadStore(t)
	p, ok := s.Get("hello-world")
	if !ok {
		t.Fatal("hello-world missing")
	}
	if p.Author != "Tester" || p.Category != "Engineering" {
		t.Errorf("front matter not parsed: %+v", p)
	}
	if len(p.Tags) != 2 {
		t.Errorf("want 2 tags, got %v", p.Tags)
	}
	if p.Date.Year() != 2026 || p.Date.Month() != 5 {
		t.Errorf("date parse wrong: %v", p.Date)
	}
	if !strings.Contains(p.HTML, "<strong>body</strong>") {
		t.Errorf("markdown not rendered: %q", p.HTML)
	}
	if p.ReadingMins < 1 {
		t.Error("reading time should be at least 1")
	}
	if p.DateLabel() != "1 May 2026" {
		t.Errorf("date label: %q", p.DateLabel())
	}
}

func TestRelatedByTag(t *testing.T) {
	s := loadStore(t)
	rel := s.Related("hello-world", 3)
	if len(rel) != 1 || rel[0].Slug != "older-post" {
		t.Errorf("related: %+v", rel)
	}
}

func TestMissingTitleFails(t *testing.T) {
	fsys := fstest.MapFS{"content/blog/bad.md": {Data: []byte("---\nslug: bad\n---\nno title")}}
	if _, err := Load(fsys, "content/blog"); err == nil {
		t.Error("expected error for missing title")
	}
}
