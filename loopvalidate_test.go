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

// DR-0042 7: configuration errors and validate findings for the loops.

func TestALoopFolderThatIsAlsoASubsiteIsAConfigurationError(t *testing.T) {
	for name, yaml := range map[string]string{
		"a directory entry on a subsite folder": "subsites:\n  - url: http://localhost:8000/docs\nsequences:\n  - path: docs/\n",
		"a trailing slash on the subsite":       "subsites:\n  - url: http://localhost:8000/docs/\nsequences:\n  - path: docs/\n",
		"a path that leaves the site":           "sequences:\n  - path: ../elsewhere/\n",
		"a list file that leaves the site":      "sequences:\n  - path: ../elsewhere.md\n",
	} {
		newWorkspace(t, true)
		setConfig(t, yaml)
		_, err := runValidate(t)
		wantClass(t, name, err, classConfig)
	}
}

// A subsite elsewhere is no conflict, and neither is a list file in a subsite's
// folder (it is a list file, not a loop folder).
func TestASequenceBesideASubsiteIsFine(t *testing.T) {
	newWorkspace(t, true)
	setConfig(t, "subsites:\n  - url: http://localhost:8000/docs\nsequences:\n  - path: blog/\n")
	if out, err := runValidate(t); err != nil && ExitCodeFor(err) == classConfig {
		t.Errorf("a configuration error:\n%s\n%v", out, err)
	}
}

// loopSite is derivedNavSite with blog/ as a date loop, generated.
func loopSite(t *testing.T) (htdocs string) {
	t.Helper()
	htdocs = seqSite(t, "sequences:\n  - path: blog/\n    order: date\n")
	if err := runIn(t, "generate"); err != nil {
		t.Fatal(err)
	}
	return htdocs
}

const blogLoopOutline = "blog/.well-known/toc.opml"

func TestValidateIsQuietWhenTheLoopOutlinesAreCurrent(t *testing.T) {
	loopSite(t)
	out, _ := runValidate(t)
	for _, code := range []string{"toc-stale", "toc-folder-stale", "toc-member-unpublished"} {
		if line, ok := finding(out, "", "warning", code); ok {
			t.Errorf("unexpected %s: %s", code, line)
		}
	}
}

func TestValidateReportsAMissingOrOutOfDateLoopOutline(t *testing.T) {
	htdocs := loopSite(t)
	os.Remove(filepath.Join(htdocs, filepath.FromSlash(blogLoopOutline)))
	out, _ := runValidate(t)
	if line, ok := finding(out, blogLoopOutline, "warning", "toc-stale"); !ok || !strings.Contains(line, "missing") {
		t.Errorf("a missing loop outline:\n%s", out)
	}
	runIn(t, "generate")
	os.WriteFile(filepath.Join(htdocs, filepath.FromSlash(blogLoopOutline)),
		[]byte("<?xml version=\"1.0\"?>\n<opml version=\"2.0\"><head><generator>antenna</generator></head><body></body></opml>\n"), 0o664)
	out, _ = runValidate(t)
	if line, ok := finding(out, blogLoopOutline, "warning", "toc-stale"); !ok || !strings.Contains(line, "out of date") {
		t.Errorf("an out-of-date loop outline:\n%s", out)
	}
}

// An outline antenna wrote for a loop that is no longer declared is reported,
// not deleted; an outline antenna did not write is left out of it.
func TestValidateReportsAStaleFolderOutlineButNotOneAntennaDidNotWrite(t *testing.T) {
	htdocs := loopSite(t)
	// the loop goes away
	cfg, _ := os.ReadFile("antenna.yaml")
	os.WriteFile("antenna.yaml", []byte(strings.Replace(string(cfg), "sequences:\n  - path: blog/\n    order: date\n", "", 1)), 0o664)
	if strings.Contains(readText(t, "antenna.yaml"), "blog/") {
		t.Fatal("the test did not remove the sequence")
	}
	// somebody else's outline, in another folder
	other := filepath.Join(htdocs, "notes", ".well-known")
	os.MkdirAll(other, 0o775)
	os.WriteFile(filepath.Join(other, "toc.opml"), []byte("<?xml version=\"1.0\"?>\n<opml version=\"2.0\"><head><title>n</title></head><body></body></opml>\n"), 0o664)
	out, _ := runValidate(t)
	if line, ok := finding(out, blogLoopOutline, "warning", "toc-folder-stale"); !ok || !strings.Contains(line, "no longer") {
		t.Errorf("toc-folder-stale for blog:\n%s", out)
	}
	if _, ok := finding(out, "notes/.well-known/toc.opml", "warning", "toc-folder-stale"); ok {
		t.Errorf("an outline antenna did not write is reported:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(htdocs, filepath.FromSlash(blogLoopOutline))); err != nil {
		t.Errorf("validate removed the file: %s", err)
	}
}

// A list file's link that is not a stop of the tour is reported at the list
// file: one that is not published, and one that is published but is neither a
// page, a post nor a collection's items file.
func TestValidateReportsAListFileLinkThatIsNotAStop(t *testing.T) {
	htdocs := seqSite(t, "sequences:\n  - path: index.md\n")
	body := "[A](a.md)\n[Gone](gone.md)\n[Loose](loose.md)\n[Elsewhere](https://elsewhere.example/x.md)\n[Pic](pic.png)\n"
	os.WriteFile(filepath.Join(htdocs, "index.md"), []byte("---\ntitle: Home\n---\n"+body), 0o664)
	os.WriteFile(filepath.Join(htdocs, "loose.md"), []byte("# loose\n"), 0o664)
	runIn(t, "generate")
	out, _ := runValidate(t)
	var lines []string
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "toc-member-unpublished") {
			lines = append(lines, l)
		}
	}
	joined := strings.Join(lines, "\n")
	if len(lines) != 2 || !strings.Contains(joined, "gone.md") || !strings.Contains(joined, "loose.md") {
		t.Errorf("want one finding each for gone.md and loose.md, got:\n%s", joined)
	}
	for _, l := range lines {
		if !strings.HasPrefix(l, "index.md") || !strings.Contains(l, ": warning: ") {
			t.Errorf("a finding is reported at the list file as a warning: %s", l)
		}
	}
	if strings.Contains(joined, "a.md") && !strings.Contains(joined, "gone.md") {
		t.Errorf("a.md is a stop and is not reported:\n%s", joined)
	}
}

// A directory entry is judged by its loop, which holds everything under the
// folder, not by DR-0026's direct children: a blog folder whose posts are in
// dated sub-folders is not empty, and a post a series list also holds is not an
// overlap with the folder.
func TestAFolderLoopIsNotReportedEmptyOrOverlapping(t *testing.T) {
	htdocs := seqSite(t, "sequences:\n  - path: blog/\n    order: date\n  - path: series/s.md\n")
	seqList(t, htdocs, "- [C](/blog/2026/11/19/c.md)\n- [A](/blog/2026/10/30/a.md)\n")
	runIn(t, "generate")
	out, _ := runValidate(t)
	for _, code := range []string{"sequence-empty", "sequence-overlap"} {
		if line, ok := finding(out, "antenna.yaml", "info", code); ok {
			t.Errorf("unexpected %s: %s", code, line)
		}
	}
}
