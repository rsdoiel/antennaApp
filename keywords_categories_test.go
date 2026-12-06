/*
antennaApp is a package for creating and curating blog, link blogs and social websites
Copyright (C) 2025 R. S. Doiel

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
*/
package antennaApp

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
)

// feedCategories posts one post per front matter block given, runs generate,
// and returns the <category> values of each item in pages.xml, keyed by title.
func feedCategories(t *testing.T, posts map[string]string) map[string][]string {
	t.Helper()
	newWorkspace(t, true)
	os.MkdirAll("blog/2026/12/06", 0o775)
	for title, extra := range posts {
		p := fmt.Sprintf("blog/2026/12/06/%s.md", strings.ToLower(title))
		fm := fmt.Sprintf("---\ntitle: %s\npostPath: %s\npubDate: \"2026-12-06\"\n%s---\nBody.\n", title, p, extra)
		if err := os.WriteFile(p, []byte(fm), 0o664); err != nil {
			t.Fatal(err)
		}
		if err := runIn(t, "post", p); err != nil {
			t.Fatalf("post %s: %s", p, err)
		}
	}
	if err := runIn(t, "generate"); err != nil {
		t.Fatalf("generate: %s", err)
	}
	feed := readText(t, "pages.xml")
	out := map[string][]string{}
	for _, item := range strings.Split(feed, "<item>")[1:] {
		title := regexp.MustCompile(`<title><!\[CDATA\[(.*?)\]\]></title>|<title>(.*?)</title>`).FindStringSubmatch(item)
		name := title[1] + title[2]
		for _, c := range regexp.MustCompile(`<category>(.*?)</category>`).FindAllStringSubmatch(item, -1) {
			out[name] = append(out[name], c[1])
		}
		if _, ok := out[name]; !ok {
			out[name] = nil
		}
	}
	return out
}

// Issue #29: the front matter key the help text documents as "list of tags"
// reached the page's <meta> elements but not the feed. keywords and categories
// are merged: categories first, then the keywords not already there (compared
// without regard to case), each once.
func TestKeywordsBecomeFeedCategories(t *testing.T) {
	got := feedCategories(t, map[string]string{
		"Kw":    "keywords: [Oberon, programming]\n",
		"Cat":   "categories: [news]\n",
		"Both":  "categories: [news, Oberon]\nkeywords: [oberon, Pascal, news]\n",
		"Plain": "",
	})
	want := map[string]string{
		"Kw":    "Oberon|programming",
		"Cat":   "news",
		"Both":  "news|Oberon|Pascal",
		"Plain": "",
	}
	for title, w := range want {
		if g := strings.Join(got[title], "|"); g != w {
			t.Errorf("%s: categories %q, want %q", title, g, w)
		}
	}
}

// A single keyword written as a string, not a list, counts too.
func TestAKeywordsStringIsOneCategory(t *testing.T) {
	got := feedCategories(t, map[string]string{"One": "keywords: Oberon\n"})
	if g := strings.Join(got["One"], "|"); g != "Oberon" {
		t.Errorf("categories %q, want Oberon", g)
	}
}
