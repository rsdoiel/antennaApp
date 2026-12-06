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

	"github.com/rsdoiel/opml"
)

// DR-0042: a directory entry in sequences is a closed loop with its own
// table of contents, included from the root's.

// loopTOC generates the table of contents of tocSite with the sequences given
// and returns the root outline, the htdocs and what generate warned.
func loopTOC(t *testing.T, seqs ...Sequence) (root *opml.OPML, htdocs, warned string) {
	t.Helper()
	cfg, htdocs := tocSite(t)
	cfg.Sequences = seqs
	var eout bytes.Buffer
	if err := cfg.GenerateTOC(&eout); err != nil {
		t.Fatalf("GenerateTOC: %s\n%s", err, eout.String())
	}
	root, _ = readTOC(t, htdocs)
	return root, htdocs, eout.String()
}

// readFolderTOC parses FOLDER/.well-known/toc.opml and returns its urls, in
// order, with the address prefix removed.
func readFolderTOC(t *testing.T, htdocs, folder string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(htdocs, filepath.FromSlash(folder), ".well-known", "toc.opml"))
	if err != nil {
		t.Fatalf("%s outline not written: %s", folder, err)
	}
	o, err := opml.Parse(b)
	if err != nil {
		t.Fatalf("%s outline does not parse: %s\n%s", folder, err, b)
	}
	var urls []string
	for _, e := range o.Body.Outline {
		if len(e.Outline) > 0 {
			t.Errorf("%s outline nests %q; a loop's outline is flat", folder, e.Text)
		}
		urls = append(urls, strings.TrimPrefix(e.URL, "https://example.org/"))
	}
	return urls
}

func rootIncludes(root *opml.OPML) (urls []string) {
	for _, o := range root.Body.Outline {
		if o.Type == "include" {
			urls = append(urls, o.URL)
		}
	}
	return urls
}

// A directory entry writes the folder's own outline in the entry's order and
// takes the folder's documents out of the root's groups; the root gets one
// top-level include for it.
func TestADirectoryEntryWritesTheFoldersOutlineAndARootInclude(t *testing.T) {
	root, htdocs, _ := loopTOC(t, Sequence{Path: "blog/", Order: "date"})
	got := readFolderTOC(t, htdocs, "blog")
	want := []string{
		"blog/2025/12/25/old.md", "blog/2026/10/30/a.md", "blog/2026/11/02/b.md", "blog/2026/11/19/c.md",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("blog outline:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if inc := rootIncludes(root); len(inc) != 1 || inc[0] != "https://example.org/blog/.well-known/toc.opml" {
		t.Errorf("root includes %v", inc)
	}
	if find(root.Body.Outline, "Posts") != nil {
		t.Error("the posts are in a loop; the root's Posts group should be gone")
	}
	if find(root.Body.Outline, "Pages") == nil || find(root.Body.Outline, "Collections") == nil {
		t.Errorf("the root keeps what no loop claims: %v", texts(root.Body.Outline))
	}
	// BonBon scopes a page to an include only when the include is a direct
	// child of the body, and does not read includes inside includes.
	for _, o := range root.Body.Outline {
		if o.Type != "include" && len(o.Outline) > 0 {
			for _, c := range o.Outline {
				if c.Type == "include" {
					t.Errorf("include nested in %q", o.Text)
				}
			}
		}
	}
}

// The folder's outline carries titles and addresses like the root's.
func TestAFolderOutlineIsAnOutlineOfTheSitesAddresses(t *testing.T) {
	_, htdocs, _ := loopTOC(t, Sequence{Path: "blog/", Order: "date-desc"})
	b, _ := os.ReadFile(filepath.Join(htdocs, "blog", ".well-known", "toc.opml"))
	o, err := opml.Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if got := o.Body.Outline[0]; got.Text != "Third November" || got.URL != "https://example.org/blog/2026/11/19/c.md" {
		t.Errorf("date-desc starts with %q %q", got.Text, got.URL)
	}
	if !strings.HasPrefix(string(b), "<?xml") {
		t.Errorf("no XML declaration:\n%s", b)
	}
}

// name order is by path; it is the default.
func TestADirectoryEntryDefaultsToNameOrder(t *testing.T) {
	_, htdocs, _ := loopTOC(t, Sequence{Path: "blog/"})
	got := readFolderTOC(t, htdocs, "blog")
	want := []string{
		"blog/2025/12/25/old.md", "blog/2026/10/30/a.md", "blog/2026/11/02/b.md", "blog/2026/11/19/c.md",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("blog outline:\n%s", strings.Join(got, "\n"))
	}
}

// The longest path claims a document. The outer folder's outline leaves out
// the inner folder's documents, and the root lists the shallower include
// first: BonBon takes the last include whose folder is a prefix of the page.
func TestTheLongestPathClaimsAndIncludesRunShallowToDeep(t *testing.T) {
	// the deeper entry is written first in antenna.yaml on purpose
	root, htdocs, _ := loopTOC(t,
		Sequence{Path: "blog/2026/", Order: "date"},
		Sequence{Path: "blog/", Order: "date"})
	outer := readFolderTOC(t, htdocs, "blog")
	if strings.Join(outer, "\n") != "blog/2025/12/25/old.md" {
		t.Errorf("blog outline should hold only what blog/2026/ does not:\n%s", strings.Join(outer, "\n"))
	}
	inner := readFolderTOC(t, htdocs, "blog/2026")
	if strings.Join(inner, "\n") != "blog/2026/10/30/a.md\nblog/2026/11/02/b.md\nblog/2026/11/19/c.md" {
		t.Errorf("blog/2026 outline:\n%s", strings.Join(inner, "\n"))
	}
	want := []string{
		"https://example.org/blog/.well-known/toc.opml",
		"https://example.org/blog/2026/.well-known/toc.opml",
	}
	if got := rootIncludes(root); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("root includes %v, want %v", got, want)
	}
}

// Unrelated folders keep the order antenna.yaml gives them.
func TestUnrelatedFoldersKeepTheConfiguredOrder(t *testing.T) {
	root, _, _ := loopTOC(t,
		Sequence{Path: "series/"},
		Sequence{Path: "blog/", Order: "date"})
	want := []string{
		"https://example.org/series/.well-known/toc.opml",
		"https://example.org/blog/.well-known/toc.opml",
	}
	if got := rootIncludes(root); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("root includes %v, want %v", got, want)
	}
}

// A folder with nothing listed in it writes no outline and no include; a
// site with no directory entry writes the root alone, as before.
func TestAFolderWithNothingInItIsLeftOut(t *testing.T) {
	root, htdocs, _ := loopTOC(t, Sequence{Path: "empty/"})
	if inc := rootIncludes(root); len(inc) != 0 {
		t.Errorf("includes for an empty folder: %v", inc)
	}
	if _, err := os.Stat(filepath.Join(htdocs, "empty")); err == nil {
		t.Error("a folder was created for a loop with no members")
	}
	if find(root.Body.Outline, "Posts") == nil {
		t.Error("with no loop the posts stay in the root")
	}
}

func TestNoSequencesWritesNoFolderOutline(t *testing.T) {
	_, htdocs, _ := loopTOC(t)
	if _, err := os.Stat(filepath.Join(htdocs, "blog", ".well-known")); err == nil {
		t.Error("a folder outline was written with no sequences")
	}
}

// A list file entry is not a directory entry: slice (a) leaves it to its own
// rules (DR-0026), so it writes no folder outline of its own here.
func TestAListFileEntryIsNotAFolderLoopHere(t *testing.T) {
	root, htdocs, _ := loopTOC(t, Sequence{Path: "series/books.md"})
	if inc := rootIncludes(root); len(inc) != 0 {
		t.Errorf("includes %v", inc)
	}
	if _, err := os.Stat(filepath.Join(htdocs, "series", ".well-known")); err == nil {
		t.Error("a list file wrote a folder outline")
	}
}

// Run twice: the files do not change (writeStable, DR-0011), and a folder
// outline whose loop is gone is left alone (validate reports it, slice e).
func TestFolderOutlinesAreStableAcrossRuns(t *testing.T) {
	cfg, htdocs := tocSite(t)
	cfg.Sequences = []Sequence{{Path: "blog/", Order: "date"}}
	var eout bytes.Buffer
	if err := cfg.GenerateTOC(&eout); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(htdocs, "blog", ".well-known", "toc.opml")
	first, _ := os.ReadFile(p)
	st1, _ := os.Stat(p)
	if err := cfg.GenerateTOC(&eout); err != nil {
		t.Fatal(err)
	}
	second, _ := os.ReadFile(p)
	st2, _ := os.Stat(p)
	if !bytes.Equal(first, second) || !st1.ModTime().Equal(st2.ModTime()) {
		t.Error("a second run rewrote the folder outline")
	}
}

// ---- Slice (c): a list file orders its own folder's loop (DR-0042 4) ----

// listPage writes a list file: published under htdocs with the body given, and,
// when asPage, also a page of the site so the outline lists it.
func listPage(t *testing.T, htdocs, md, body string, asPage bool) {
	t.Helper()
	src := "---\ntitle: List " + md + "\n---\n" + body
	p := filepath.Join(htdocs, filepath.FromSlash(md))
	os.MkdirAll(filepath.Dir(p), 0o775)
	if err := os.WriteFile(p, []byte(src), 0o664); err != nil {
		t.Fatal(err)
	}
	if asPage {
		os.MkdirAll(filepath.Dir(md), 0o775)
		os.WriteFile(md, []byte(src), 0o664)
		addPage(t, "pages.db", strings.TrimSuffix(md, ".md")+".html")
	}
}

func rootURLs(root *opml.OPML) []string {
	var out []string
	var walk func(os []*opml.Outline)
	walk = func(os []*opml.Outline) {
		for _, o := range os {
			if o.URL != "" && o.Type != "include" {
				out = append(out, strings.TrimPrefix(o.URL, "https://example.org/"))
			}
			walk(o.Outline)
		}
	}
	walk(root.Body.Outline)
	return out
}

// A list file in the root folder orders the root outline: its members first,
// in its order, collections included, then the rest in alphabetical order, and
// the posts that no loop claims stay in their calendar group.
func TestARootListFileOrdersTheRootOutline(t *testing.T) {
	cfg, htdocs := tocSite(t)
	listPage(t, htdocs, "index.md",
		"* [News](news_items.md)\n* [Books](series/books.md)\n* [About](about.md)\n* [Elsewhere](https://elsewhere.example/)\n", true)
	cfg.Sequences = []Sequence{{Path: "index.md"}}
	var eout bytes.Buffer
	if err := cfg.GenerateTOC(&eout); err != nil {
		t.Fatalf("%s\n%s", err, eout.String())
	}
	root, _ := readTOC(t, htdocs)
	got := rootURLs(root)
	// posts come last, oldest first, as before
	want := []string{
		"index.md",                                     // the list file is the first stop
		"news_items.md", "series/books.md", "about.md", // then its links, in its order
		"blog/2025/12/25/old.md", "blog/2026/10/30/a.md", "blog/2026/11/02/b.md", "blog/2026/11/19/c.md",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("root order:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if find(root.Body.Outline, "Posts") == nil {
		t.Errorf("the posts keep their group: %v", texts(root.Body.Outline))
	}
	if len(rootIncludes(root)) != 0 {
		t.Errorf("a root list file makes no include: %v", rootIncludes(root))
	}
}

// Stragglers are in alphabetical order, ignoring case, whatever kind they are.
func TestRootStragglersAreAlphabetical(t *testing.T) {
	cfg, htdocs := tocSite(t)
	listPage(t, htdocs, "index.md", "[Books](series/books.md)\n", true)
	cfg.Sequences = []Sequence{{Path: "index.md"}}
	cfg.GenerateTOC(&bytes.Buffer{})
	root, _ := readTOC(t, htdocs)
	got := rootURLs(root)
	want := []string{"index.md", "series/books.md", "about.md", "news_items.md"}
	if strings.Join(got[:4], "\n") != strings.Join(want, "\n") {
		t.Errorf("order %v, want it to start %v", got, want)
	}
}

// A list file in a folder with no directory entry makes that folder's loop:
// its members first, then the folder's other documents alphabetically. A
// member that lies outside the folder stays where it was. Two list files in
// one folder are read in the order antenna.yaml gives them, each member once.
func TestAListFileInAFolderMakesThatFoldersLoop(t *testing.T) {
	cfg, htdocs := tocSite(t)
	for _, md := range []string{"series/a.md", "series/z.md"} {
		addPage(t, "pages.db", strings.TrimSuffix(md, ".md")+".html")
		os.WriteFile(md, []byte("# "+md+"\n"), 0o664)
		publish(t, htdocs, md)
	}
	listPage(t, htdocs, "series/index.md", "[Z](z.md)\n[Books](/series/books.md)\n[About](/about.md)\n", true)
	listPage(t, htdocs, "series/other.md", "[A](a.md)\n[Z again](z.md)\n", false)
	cfg.Sequences = []Sequence{{Path: "series/index.md"}, {Path: "series/other.md"}}
	var eout bytes.Buffer
	if err := cfg.GenerateTOC(&eout); err != nil {
		t.Fatalf("%s\n%s", err, eout.String())
	}
	got := readFolderTOC(t, htdocs, "series")
	want := []string{"series/index.md", "series/z.md", "series/books.md", "series/a.md"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("series loop:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	root, _ := readTOC(t, htdocs)
	if inc := rootIncludes(root); len(inc) != 1 || inc[0] != "https://example.org/series/.well-known/toc.opml" {
		t.Errorf("root includes %v", inc)
	}
	rootGot := rootURLs(root)
	if !strings.Contains(strings.Join(rootGot, " "), "about.md") {
		t.Errorf("about.md lies outside series/ and stays in the root: %v", rootGot)
	}
	for _, u := range rootGot {
		if strings.HasPrefix(u, "series/") {
			t.Errorf("%s is in the series loop and should not be in the root", u)
		}
	}
}

// A list file inside a directory entry's folder orders that loop: its members
// first, then the rest in the entry's order.
func TestAListFileInsideADirectoryEntryOrdersItsLoop(t *testing.T) {
	cfg, htdocs := tocSite(t)
	listPage(t, htdocs, "blog/index.md", "[C](2026/11/19/c.md)\n[A](2026/10/30/a.md)\n", false)
	cfg.Sequences = []Sequence{{Path: "blog/", Order: "date"}, {Path: "blog/index.md"}}
	var eout bytes.Buffer
	if err := cfg.GenerateTOC(&eout); err != nil {
		t.Fatalf("%s\n%s", err, eout.String())
	}
	got := readFolderTOC(t, htdocs, "blog")
	want := []string{
		"blog/2026/11/19/c.md", "blog/2026/10/30/a.md", // the list
		"blog/2025/12/25/old.md", "blog/2026/11/02/b.md", // the rest, by date
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("blog loop:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A link the outline does not list (not published, or not Markdown) is not a
// member; the rest are.
func TestLinksThatAreNotListedAreNotMembers(t *testing.T) {
	cfg, htdocs := tocSite(t)
	listPage(t, htdocs, "index.md", "[Gone](gone.md)\n[News](news_items.md)\n[Pic](pic.png)\n", true)
	cfg.Sequences = []Sequence{{Path: "index.md"}}
	cfg.GenerateTOC(&bytes.Buffer{})
	root, _ := readTOC(t, htdocs)
	got := rootURLs(root)
	if got[0] != "index.md" || got[1] != "news_items.md" {
		t.Errorf("order %v", got)
	}
	for _, u := range got {
		if u == "gone.md" || u == "pic.png" {
			t.Errorf("%s is not a member", u)
		}
	}
}
