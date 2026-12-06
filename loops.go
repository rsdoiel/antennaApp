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
along with this program.  If not, see <https://www.gnu.org/licenses/>.
*/
package antennaApp

import (
	"encoding/xml"
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/rsdoiel/opml"
)

// loopFolder is the closed loop of one directory entry in sequences (DR-0042):
// the documents under a folder, in the entry's order. BonBon gives every page
// under a folder that has its own outline, included from the root's, the arrows
// of that outline alone.
type loopFolder struct {
	folder  string // slash separated, relative to htdocs, ends in "/": "blog/"
	order   string // name (the default), date or date-desc
	entries []tocEntry
}

// outlinePath is where the loop's outline is written, relative to htdocs.
func (l loopFolder) outlinePath() string {
	return l.folder + ".well-known/toc.opml"
}

// label names the loop's include in the root outline: the folder.
func (l loopFolder) label() string { return strings.TrimSuffix(l.folder, "/") }

/** claimLoops gives each listed document to the directory entry of sequences
 * with the longest path that contains it (DR-0042 2) and returns the loops, in
 * the order the root outline must list their includes, and what no loop
 * claimed. BonBon takes the last include whose folder is a prefix of a page's
 * address, not the longest, so a folder that is a prefix of another is listed
 * before it whatever order antenna.yaml gives them; unrelated folders keep the
 * configured order. An entry for the site root ("/") and a list file are not
 * loops here, and a directory with no listed document makes no loop.
 *
 * Parameters:
 *   htdocs (string)       — the directory the site is published in, to read dates
 *   groups ([][]tocEntry) — the listed documents, one slice per group
 *
 * Returns:
 *   []loopFolder  — the loops with their entries in each loop's order
 *   [][]tocEntry  — groups, each without the documents a loop claimed
 *
 * Example:
 *   loops, rest := cfg.claimLoops(htdocs, [][]tocEntry{pages, collections, posts})
 */
func (cfg *AppConfig) claimLoops(htdocs string, groups [][]tocEntry) ([]loopFolder, [][]tocEntry) {
	var loops []*loopFolder
	for _, seq := range cfg.Sequences {
		if !seq.isDir() {
			continue
		}
		folder := path.Clean(strings.TrimPrefix(strings.TrimSpace(seq.Path), "/"))
		if folder == "." || folder == "" {
			continue // the site root is not a folder loop
		}
		loops = append(loops, &loopFolder{folder: folder + "/", order: seq.Order})
	}
	rest := make([][]tocEntry, len(groups))
	for i, g := range groups {
		for _, e := range g {
			var best *loopFolder
			for _, l := range loops {
				if strings.HasPrefix(e.md, l.folder) && (best == nil || len(l.folder) > len(best.folder)) {
					best = l
				}
			}
			if best == nil {
				rest[i] = append(rest[i], e)
				continue
			}
			best.entries = append(best.entries, e)
		}
	}
	var out []loopFolder
	for _, l := range loops {
		if len(l.entries) == 0 {
			continue
		}
		sortLoop(htdocs, l)
		// A shallower folder goes before the first deeper one already listed.
		at := len(out)
		for i, o := range out {
			if strings.HasPrefix(o.folder, l.folder) {
				at = i
				break
			}
		}
		out = append(out, loopFolder{})
		copy(out[at+1:], out[at:])
		out[at] = *l
	}
	return out, rest
}

// sortLoop puts a loop's entries in the entry's order; ties by path.
func sortLoop(htdocs string, l *loopFolder) {
	when := map[string]int64{}
	for _, e := range l.entries {
		when[e.md] = markdownDate(htdocs, e).UnixNano()
	}
	sort.SliceStable(l.entries, func(i, j int) bool {
		a, b := l.entries[i], l.entries[j]
		switch l.order {
		case "date":
			if when[a.md] != when[b.md] {
				return when[a.md] < when[b.md]
			}
		case "date-desc":
			if when[a.md] != when[b.md] {
				return when[a.md] > when[b.md]
			}
		}
		return a.md < b.md
	})
}

/** loopOutline renders a loop's own table of contents: a flat outline of its
 * documents in its order, with the addresses made from base (DR-0042 1). It
 * is flat because BonBon reads only the order of the lines.
 *
 * Parameters:
 *   base (string)   — the site's base address without a trailing slash
 *   loop (loopFolder) — the loop to write
 *
 * Returns:
 *   []byte — the file, with its XML declaration
 *   error  — a failure to build the document
 *
 * Example:
 *   data, err := loopOutline("https://example.org", loop)
 */
func loopOutline(base string, loop loopFolder) ([]byte, error) {
	o := opml.New()
	o.Head.Title = tocTitle(base) + "/" + loop.label()
	o.Head.Modified = rssDate(clock())
	o.Body.Outline = nil
	for _, e := range loop.entries {
		o.Body.Outline = append(o.Body.Outline, &opml.Outline{Text: e.text, URL: tocAddress(base, e.md)})
	}
	src, err := xml.MarshalIndent(o, "", "\t")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", loop.outlinePath(), err)
	}
	return []byte(xml.Header + string(src) + "\n"), nil
}

// loopInclude is the root outline's include for a loop.
func loopInclude(base string, loop loopFolder) *opml.Outline {
	return &opml.Outline{Type: "include", Text: loop.label(), URL: tocAddress(base, loop.outlinePath())}
}
