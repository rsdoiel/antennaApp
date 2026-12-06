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
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// DR-0042 6: the arrows antenna writes into its HTML follow the same loops
// as toc.opml, and wrap at the ends as BonBon's do; a loop's members get no
// urlPrev or urlNext in the Markdown copy.

// A directory loop's posts follow its order, and its ends wrap. derivedNavSite
// has posts a (Oct 30), b (Nov 2), c (Nov 19).
func TestADirectoryLoopGivesItsPostsArrowsInItsOrderAndWraps(t *testing.T) {
	htdocs := seqSite(t, "sequences:\n  - path: blog/\n    order: date-desc\n")
	if err := runIn(t, "generate"); err != nil {
		t.Fatal(err)
	}
	// newest first: c, b, a
	for html, want := range map[string][2]string{
		postC: {"../../10/30/a.html", "../02/b.html"}, // the first wraps back to the last
		postB: {"../19/c.html", "../../10/30/a.html"},
		postA: {"../../11/02/b.html", "../../11/19/c.html"}, // the last wraps on to the first
	} {
		if got := arrows(t, htdocs, html); got != want {
			t.Errorf("%s: %v, want %v", html, got, want)
		}
	}
}

// The folder's own index is a stop of its loop (the loop is every document
// under the folder), the ends wrap, and name order ignores case.
func TestADirectoryLoopOfPagesWrapsAndKeepsTheIndex(t *testing.T) {
	htdocs := dirSite(t, "")
	for html, want := range map[string][2]string{
		"docs/a.html":     {"index.html", "b.html"},
		"docs/b.html":     {"a.html", "c.html"},
		"docs/c.html":     {"b.html", "index.html"},
		"docs/index.html": {"c.html", "a.html"},
	} {
		if got := arrows(t, htdocs, html); got != want {
			t.Errorf("%s: %v, want %v", html, got, want)
		}
	}
}

// The Markdown copy of a loop's member has no urlPrev or urlNext: BonBon takes
// them from the outline, and a copy that named other neighbours would win.
func TestTheMarkdownCopyOfALoopMemberHasNoArrowKeys(t *testing.T) {
	htdocs := seqSite(t, "sequences:\n  - path: docs/\n")
	os.MkdirAll("docs", 0o775)
	os.MkdirAll(filepath.Join(htdocs, "docs"), 0o775)
	for _, n := range []string{"a", "b"} {
		src := "---\ntitle: " + n + "\n---\n# " + n + "\n"
		os.WriteFile("docs/"+n+".md", []byte(src), 0o664)
		os.WriteFile(filepath.Join(htdocs, "docs", n+".md"), []byte(src), 0o664)
		runIn(t, "page", "docs/"+n+".md", "docs/"+n+".html")
	}
	os.WriteFile("docs/c.txt", []byte("---\ntitle: c\n---\n# c\n"), 0o664)
	if err := runIn(t, "page", "docs/c.txt", "docs/c.md", "docs/c.html"); err != nil {
		t.Fatal(err)
	}
	if err := runIn(t, "generate"); err != nil {
		t.Fatal(err)
	}
	if fm := frontMatterOf(t, filepath.Join(htdocs, "docs/c.md")); strings.Contains(fm, "urlPrev") || strings.Contains(fm, "urlNext") {
		t.Errorf("a loop member's copy carries arrow keys:\n%s", fm)
	}
	// ... and its HTML still shows them.
	if got := arrows(t, htdocs, "docs/c.html"); got == [2]string{"", ""} {
		t.Error("the HTML of a loop member has no arrows")
	}
}

// A post that a list file places in a series keeps the series' arrows
// (DR-0042 5) although the directory loop of blog/ holds it too; the posts
// outside any series follow the loop.
func TestASeriesPostKeepsTheSeriesArrowsInsideADirectoryLoop(t *testing.T) {
	htdocs := seqSite(t, "sequences:\n  - path: blog/\n    order: date\n  - path: series/s.md\n")
	seqList(t, htdocs, "- [C](/blog/2026/11/19/c.md)\n- [A](/blog/2026/10/30/a.md)\n")
	if err := runIn(t, "generate"); err != nil {
		t.Fatal(err)
	}
	if got := arrows(t, htdocs, postA); got != [2]string{"../../11/19/c.html", ""} {
		t.Errorf("a is second in its series: %v", got)
	}
	if got := arrows(t, htdocs, postB); got != [2]string{"../../10/30/a.html", "../19/c.html"} {
		t.Errorf("b is in no series, so it follows the blog loop: %v", got)
	}
}

// A list file in the root folder: its members (and itself) have arrows in its
// order; the stragglers after them have none, as pages have none (DR-0025 2).
func TestARootListFileGivesItsMembersArrows(t *testing.T) {
	htdocs := seqSite(t, "sequences:\n  - path: index.md\n")
	src := "---\ntitle: Home\n---\n[B](b.md)\n\n[A](a.md)\n"
	os.WriteFile("index.md", []byte(src), 0o664)
	os.WriteFile(filepath.Join(htdocs, "index.md"), []byte(src), 0o664)
	if err := runIn(t, "page", "index.md", "index.html"); err != nil {
		t.Fatal(err)
	}
	if err := runIn(t, "generate"); err != nil {
		t.Fatal(err)
	}
	// tour: index, b, a, then the straggler c, then the posts
	for html, want := range map[string][2]string{
		"index.html": {postC, "b.html"},
		"b.html":     {"index.html", "a.html"},
		"a.html":     {"b.html", "c.html"},
		"c.html":     {"", ""},
	} {
		if got := arrows(t, htdocs, html); got != want {
			t.Errorf("%s: %v, want %v", html, got, want)
		}
	}
}

// collectionSite is a site with three collections (news, views, books), each
// with one harvested item, and a list file index.md linking them in the order
// views, books, news. It runs generate twice: a collection's items file is
// what makes it a stop, and it exists only once generate has written it.
func collectionSite(t *testing.T, sequences string) (htdocs string) {
	t.Helper()
	newWorkspace(t, true)
	yaml := "base_url: https://example.org\nhtdocs: htdocs\ngenerator: page.yaml\ncollections:\n"
	for _, c := range []string{"news", "views", "books"} {
		yaml += "  - title: " + strings.ToUpper(c[:1]) + c[1:] + "\n    file: " + c + ".md\n    link: " + c + ".xml\n" +
			"    description: The " + c + ".\n    generator: page.yaml\n    dbName: " + c + ".db\n"
	}
	yaml += sequences
	if err := os.WriteFile("antenna.yaml", []byte(yaml), 0o664); err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"news", "views", "books"} {
		if err := setupDatabase(c+".md", c+".db"); err != nil {
			t.Fatal(err)
		}
		sitemapExec(t, c+".db", harvested("https://a.example/"+c, "One "+c, "d", "2026-12-01 10:00:00", "published", "Feed"))
	}
	htdocs = "htdocs"
	os.MkdirAll(htdocs, 0o775)
	src := "---\ntitle: Home\n---\n[Views](views_items.md)\n\n[Books](books_items.md)\n\n[News](news_items.md)\n"
	os.WriteFile(filepath.Join(htdocs, "index.md"), []byte(src), 0o664)
	for i := 0; i < 2; i++ {
		if err := runIn(t, "generate"); err != nil {
			t.Fatalf("generate %d: %s", i+1, err)
		}
	}
	return htdocs
}

// Issue: a collection's page is a stop of the tour but showed no arrows. It
// now has them, as links to the other collections' HTML pages, in the list
// file's order; nothing is written into its Markdown.
func TestACollectionPageHasArrowsFromTheRootListFile(t *testing.T) {
	htdocs := collectionSite(t, "sequences:\n  - path: index.md\n")
	for html, want := range map[string][2]string{
		"views_items.html": {"news_items.html", "books_items.html"},
		"books_items.html": {"views_items.html", "news_items.html"},
		"news_items.html":  {"books_items.html", "views_items.html"},
	} {
		if got := arrows(t, htdocs, html); got != want {
			t.Errorf("%s: %v, want %v", html, got, want)
		}
	}
	for _, md := range []string{"views_items.md", "books_items.md", "news_items.md"} {
		if b := readText(t, filepath.Join(htdocs, md)); strings.Contains(b, "urlPrev") || strings.Contains(b, "urlNext") {
			t.Errorf("%s carries arrow keys; the outline gives them:\n%s", md, b[:200])
		}
	}
}

// With no sequences, a collection page has no arrows, as before.
func TestACollectionPageHasNoArrowsWithoutSequences(t *testing.T) {
	htdocs := collectionSite(t, "")
	for _, html := range []string{"views_items.html", "books_items.html", "news_items.html"} {
		if got := arrows(t, htdocs, html); got != [2]string{"", ""} {
			t.Errorf("%s: %v", html, got)
		}
	}
}
