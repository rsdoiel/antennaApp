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
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// genPages builds a site whose only collection is the pages collection, runs
// the real Collection.Generate, and returns htdocs and what generate said.
func genPages(t *testing.T, before func(htdocs string), rows ...string) (htdocs, eout string) {
	t.Helper()
	cfg := sitemapSite(t, "pages.md")
	htdocs = filepath.Join(t.TempDir(), "htdocs")
	if err := os.MkdirAll(htdocs, 0775); err != nil {
		t.Fatal(err)
	}
	cfg.Htdocs = htdocs
	cfg.Collections[0].Title = "Pages"
	sitemapExec(t, "pages.db", rows...)
	if before != nil {
		before(htdocs)
	}
	var buf bytes.Buffer
	if err := cfg.Collections[0].Generate(&buf, &buf, "antenna", cfg); err != nil {
		t.Fatalf("Generate: %s\n%s", err, buf.String())
	}
	return htdocs, buf.String()
}

// A pages collection with no items to show writes no pages.html: a page with a
// header, a footer and nothing between them is not content (DR-0034 5 applied
// to the pages collection).
func TestEmptyPagesCollectionWritesNoPagesHTML(t *testing.T) {
	htdocs, eout := genPages(t, nil)
	if _, err := os.Stat(filepath.Join(htdocs, "pages.html")); err == nil {
		t.Error("pages.html was written for a pages collection with no items")
	}
	if strings.Contains(eout, "no description") {
		t.Errorf("warning about a file that is not written: %q", eout)
	}
	// The feed is unchanged: pages.xml is still written.
	if _, err := os.Stat(filepath.Join(htdocs, "pages.xml")); err != nil {
		t.Errorf("pages.xml: %s", err)
	}
}

// A pages.html left by an earlier run is removed, so the site does not serve a
// stale empty page.
func TestAStalePagesHTMLIsRemovedWhenThePagesCollectionIsEmpty(t *testing.T) {
	htdocs, _ := genPages(t, func(htdocs string) {
		os.WriteFile(filepath.Join(htdocs, "pages.html"), []byte("<html>stale</html>"), 0664)
	})
	if _, err := os.Stat(filepath.Join(htdocs, "pages.html")); err == nil {
		t.Error("the stale pages.html is still there")
	}
}

// With a published item the pages collection still writes pages.html, and
// still writes no pages_items.md (it keeps its own settings).
func TestPagesCollectionWithItemsStillWritesPagesHTML(t *testing.T) {
	htdocs, eout := genPages(t, nil,
		harvested("https://a.example/one", "One", "d", "2026-11-18 10:00:00", "published", "Feed"))
	if _, err := os.Stat(filepath.Join(htdocs, "pages.html")); err != nil {
		t.Fatalf("no pages.html: %s", err)
	}
	if _, err := os.Stat(filepath.Join(htdocs, "pages_items.md")); err == nil {
		t.Error("pages_items.md was written for the pages collection")
	}
	if strings.Contains(eout, "no description") {
		t.Errorf("the pages collection now warns about a description: %q", eout)
	}
}
