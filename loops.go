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

// loopGenerator marks an outline antenna wrote for a loop, so validate can tell
// a stale one from an outline someone else wrote (DR-0042 7).
const loopGenerator = "antenna"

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

// loopPlan is how the listed documents divide between the directory loops and
// the root outline (DR-0042).
type loopPlan struct {
	loops       []loopFolder      // in the order the root lists their includes
	rest        [][]tocEntry      // each group, without what a loop claimed or a root list file placed
	rootMembers []tocEntry        // the documents a list file in the root folder places, in its order
	owner       map[string]string // each document a loop holds or a root list file places -> its folder ("" for the root)
}

/** claimLoops divides the listed documents between the loops and the root
 * (DR-0042 1 to 4).
 *
 * A directory entry of sequences makes a loop of its folder. A list file makes
 * a loop of the folder it sits in when it links at least one listed document
 * in that folder, unless the folder already has one; a list file in the root
 * folder orders the root outline instead. Each document goes to the loop with
 * the longest path that contains it. In a loop, each of the folder's list
 * files comes first, followed by the documents it links, in document order
 * (the list files in the order of antenna.yaml, each document once), then the rest in the entry's order
 * (name, date or date-desc; name by default). A link to a document outside the
 * folder, or one the outline does not list, is not a member.
 *
 * BonBon takes the last include whose folder is a prefix of a page's address,
 * not the longest, so a folder that is a prefix of another is listed before it
 * whatever order antenna.yaml gives them; unrelated folders keep the
 * configured order. An entry for the site root ("/") makes no loop, and a
 * folder with no listed document makes none.
 *
 * Parameters:
 *   htdocs (string)       — the directory the site is published in
 *   groups ([][]tocEntry) — the listed documents, one slice per group
 *
 * Returns:
 *   loopPlan — the loops, what is left for the root, and the root list file's
 *   members
 *
 * Example:
 *   plan := cfg.claimLoops(htdocs, [][]tocEntry{pages, collections, posts})
 */
func (cfg *AppConfig) claimLoops(htdocs string, groups [][]tocEntry) loopPlan {
	type listFile struct {
		folder  string // "series/", or "" for the root
		md      string // the list file itself
		members []string
	}
	var loops []*loopFolder
	byFolder := map[string]*loopFolder{}
	var lists []listFile
	addLoop := func(folder, order string) {
		if byFolder[folder] != nil {
			return
		}
		l := &loopFolder{folder: folder, order: order}
		byFolder[folder] = l
		loops = append(loops, l)
	}
	listed := map[string]bool{}
	for _, g := range groups {
		for _, e := range g {
			listed[e.md] = true
		}
	}
	for _, seq := range cfg.Sequences {
		clean := path.Clean(strings.TrimPrefix(strings.TrimSpace(seq.Path), "/"))
		if seq.isDir() {
			if clean != "." && clean != "" {
				addLoop(clean+"/", seq.Order)
			}
			continue
		}
		folder := path.Dir(clean)
		lf := listFile{folder: "", md: clean}
		if folder != "." {
			lf.folder = folder + "/"
		}
		for _, md := range listFileMembers(htdocs, clean) {
			if listed[md] && strings.HasPrefix(md, lf.folder) {
				lf.members = append(lf.members, md)
			}
		}
		lists = append(lists, lf)
		if lf.folder != "" && len(lf.members) > 0 {
			addLoop(lf.folder, "")
		}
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
	// membersOf are the documents of pool the folder's list files link, in order.
	membersOf := func(folder string, pool []tocEntry) (placed, left []tocEntry) {
		byMD := map[string]tocEntry{}
		for _, e := range pool {
			byMD[e.md] = e
		}
		done := map[string]bool{}
		for _, lf := range lists {
			if lf.folder != folder {
				continue
			}
			// The list file is the first stop of its own members, when the
			// outline lists it (DR-0042 4).
			if e, ok := byMD[lf.md]; ok && !done[lf.md] && len(lf.members) > 0 {
				done[lf.md] = true
				placed = append(placed, e)
			}
			for _, md := range lf.members {
				if e, ok := byMD[md]; ok && !done[md] {
					done[md] = true
					placed = append(placed, e)
				}
			}
		}
		for _, e := range pool {
			if !done[e.md] {
				left = append(left, e)
			}
		}
		return placed, left
	}
	var out []loopFolder
	for _, l := range loops {
		if len(l.entries) == 0 {
			continue
		}
		placed, left := membersOf(l.folder, l.entries)
		l.entries = left
		sortLoop(htdocs, l)
		l.entries = append(placed, l.entries...)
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
	// The root list files place their documents ahead of the rest of the root.
	var pool []tocEntry
	for _, g := range rest {
		pool = append(pool, g...)
	}
	placed, _ := membersOf("", pool)
	if len(placed) > 0 {
		gone := map[string]bool{}
		for _, e := range placed {
			gone[e.md] = true
		}
		for i, g := range rest {
			var keep []tocEntry
			for _, e := range g {
				if !gone[e.md] {
					keep = append(keep, e)
				}
			}
			rest[i] = keep
		}
	}
	owner := map[string]string{}
	for _, l := range out {
		for _, e := range l.entries {
			owner[e.md] = l.folder
		}
	}
	for _, e := range placed {
		owner[e.md] = ""
	}
	return loopPlan{loops: out, rest: rest, rootMembers: placed, owner: owner}
}

// sortLoop puts a loop's entries in the entry's order; ties by path. Name order
// ignores case.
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
		return nameBefore(a.md, b.md)
	})
}

// nameBefore is alphabetical order of two paths, ignoring case, then exact.
func nameBefore(a, b string) bool {
	if la, lb := strings.ToLower(a), strings.ToLower(b); la != lb {
		return la < lb
	}
	return a < b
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
	o.Head.Generator = loopGenerator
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

/** loopNeighbours works out the previous and next of every document a loop
 * holds, and of every document a root list file places (DR-0042 6): the arrows
 * antenna writes into its HTML agree with the outline BonBon reads.
 *
 * A loop is closed: its last document's next is its first, and its first
 * document's previous is its last; a loop of one has none. The root is a tour,
 * not a loop: what the root list file places, then the rest of the root
 * outline (the pages and collections it does not place, alphabetically, then
 * the posts, oldest first), then every loop's documents in the order of the
 * includes, and it wraps at the end. Only the documents the root list file
 * places get arrows from it; the others are pages, which have none (DR-0025 2).
 *
 * Parameters:
 *   plan (loopPlan) — the loops and the root's list file members
 *
 * Returns:
 *   tocNav — the neighbours, each marked fromLoop
 *
 * Example:
 *   nav := cfg.loopNeighbours(cfg.claimLoops(htdocs, groups))
 */
func (cfg *AppConfig) loopNeighbours(plan loopPlan) tocNav {
	nav := tocNav{}
	for _, l := range plan.loops {
		n := len(l.entries)
		for i, e := range l.entries {
			nb := tocNeighbours{fromLoop: true}
			if n > 1 {
				nb.prev = l.entries[(i+n-1)%n].md
				nb.next = l.entries[(i+1)%n].md
			}
			nav[e.md] = nb
		}
	}
	if len(plan.rootMembers) == 0 {
		return nav
	}
	var tour []string
	for _, e := range plan.rootMembers {
		tour = append(tour, e.md)
	}
	left := append(append([]tocEntry{}, plan.rest[0]...), plan.rest[1]...)
	sort.SliceStable(left, func(i, j int) bool { return nameBefore(left[i].md, left[j].md) })
	for _, e := range left {
		tour = append(tour, e.md)
	}
	for i := len(plan.rest[2]) - 1; i >= 0; i-- { // held newest first, listed oldest first
		tour = append(tour, plan.rest[2][i].md)
	}
	for _, l := range plan.loops {
		for _, e := range l.entries {
			tour = append(tour, e.md)
		}
	}
	n := len(tour)
	for i := range plan.rootMembers {
		nb := tocNeighbours{fromLoop: true}
		if n > 1 {
			nb.prev = tour[(i+n-1)%n]
			nb.next = tour[(i+1)%n]
		}
		nav[tour[i]] = nb
	}
	return nav
}
