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
	"database/sql"
	"encoding/xml"
	"fmt"
	mdweb "github.com/rsdoiel/markdownweb/page"
	mdtoc "github.com/rsdoiel/markdownweb/toc"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/rsdoiel/opml"
)

const (
	// SQLTocListPages lists the pages of the pages collection with the Markdown
	// each was made from, in output path order, which is the sitemap's order.
	SQLTocListPages = `SELECT inputPath, outputPath FROM pages ORDER BY outputPath;`

	// SQLTocListPosts lists the local posts of a collection (DR-0006): items
	// with a postPath and a pubDate. Harvested items have no postPath.
	SQLTocListPosts = `SELECT ifnull(title, ''), postPath, pubDate FROM items
WHERE postPath IS NOT NULL AND postPath != '' AND pubDate IS NOT NULL AND pubDate != '';`
)

// tocFileName is where a site's table of contents goes, relative to htdocs
// (antennaApp DR-0010 5, DR-0013 1).
var tocFileName = filepath.FromSlash(mdtoc.FileName)

// tocEntry is one page, collection items page or post in the table of contents.
type tocEntry struct {
	text string // the outline's text
	md   string // the published Markdown page, slash separated, relative to htdocs
	when time.Time
}

/** GenerateTOC writes the site's table of contents, <htdocs>/.well-known/toc.opml,
 * for Markdown readers such as BonBon and cmarkbrowser (antennaApp DR-0013).
 * It is one OPML outline in up to three groups, each left out when empty:
 *
 *   - Pages: the pages collection's pages in output path order, each listed
 *     only when its Markdown is published in htdocs; the title comes from the
 *     page's front matter, else its name.
 *   - Collections: each collection that has an items page (DR-0008), in
 *     antenna.yaml order. The author's feed list is never listed.
 *   - Posts: the local posts of every collection (DR-0006), listed oldest
 *     first (BonBon's arrows read the lines downward), grouped by year then month, each listed only when its Markdown is
 *     published in htdocs.
 *
 * A directory entry in sequences (antennaApp DR-0042) takes the documents under
 * its folder out of those groups and writes them, in its order, to the folder's
 * own outline, <htdocs>/FOLDER/.well-known/toc.opml. The root outline lists an
 * include for it after the groups (a shallower folder before a deeper one), so
 * BonBon loops the arrows inside the folder.
 *
 * Addresses are absolute, made from base_url, which is required: without one
 * a warning is written and no file is. With nothing to list no file is written
 * and a stale one is removed. The file is written with writeStable, so it is
 * left alone when only its dateModified would change (DR-0011).
 *
 * Parameters:
 *   eout (io.Writer) — receives the warnings, one line each
 *
 * Returns:
 *   error — nil, or the failure of the first collection database that could
 *     not be read (generate finishes everything first); a missing base_url or
 *     nothing to list is a warning, not an error
 *
 * Example:
 *   err := cfg.GenerateTOC(os.Stderr)
 */
func (cfg *AppConfig) GenerateTOC(eout io.Writer) error {
	warnf := func(format string, args ...any) {
		fmt.Fprintf(eout, "warning: toc.opml: "+format+"\n", args...)
	}
	data, folders, state, tallyErr, err := cfg.buildTOC(warnf)
	if err != nil {
		return err
	}
	htdocs := cfg.Htdocs
	if htdocs == "" {
		htdocs = "."
	}
	tocPath := filepath.Join(htdocs, tocFileName)
	switch state {
	case tocNoBase:
		return nil
	case tocNothing:
		if err := os.Remove(tocPath); err != nil && !os.IsNotExist(err) {
			return err
		}
		return tallyErr
	}
	if err := os.MkdirAll(filepath.Dir(tocPath), 0o775); err != nil {
		return asCreate(err)
	}
	if _, err := writeStable(tocPath, data, 0o666, tocStamps...); err != nil {
		return err
	}
	// Each directory loop's own outline (DR-0042 1), in a stable order.
	names := make([]string, 0, len(folders))
	for name := range folders {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		p := filepath.Join(htdocs, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o775); err != nil {
			return asCreate(err)
		}
		if _, err := writeStable(p, folders[name], 0o666, tocStamps...); err != nil {
			return err
		}
	}
	return tallyErr
}

// tocState says what buildTOC found to write.
type tocState int

const (
	tocNoBase  tocState = iota // no base_url: no table of contents is written
	tocNothing                 // nothing to list: no table of contents is written
	tocBuilt                   // data holds the file
)

/** buildTOC works out the content of toc.opml without writing it, so generate
 * and validate agree on what the file should be (DR-0013, DR-0017 5). The
 * warnings generate prints (a page whose Markdown is not published, a post with
 * an unreadable date) go to warnf.
 *
 * Parameters:
 *   warnf (func(string, ...any)) — receives each warning as a format and arguments
 *
 * Returns:
 *   []byte   — the file, with its XML declaration, when the state is tocBuilt
 *   map[string][]byte — the outline of each directory loop (DR-0042), by its
 *              path relative to htdocs; nil when there is none
 *   tocState — whether there is a file to write
 *   error    — the failures of reading rows, to be returned after the file is written
 *   error    — a failure to build the document
 *
 * Example:
 *   data, folders, state, tallyErr, err := cfg.buildTOC(func(string, ...any) {})
 */
func (cfg *AppConfig) buildTOC(warnf func(string, ...any)) ([]byte, map[string][]byte, tocState, error, error) {
	if strings.TrimSpace(cfg.BaseURL) == "" {
		warnf("no base_url in the configuration, so no table of contents is written")
		return nil, nil, tocNoBase, nil, nil
	}
	htdocs := cfg.Htdocs
	if htdocs == "" {
		htdocs = "."
	}
	tally := &failureTally{}
	pages := cfg.tocPages(htdocs, warnf, tally)
	collections := cfg.tocCollections(htdocs)
	posts := cfg.tocPosts(htdocs, warnf, tally)

	if len(pages)+len(collections)+len(posts)+len(cfg.Subsites) == 0 {
		warnf("nothing to list (no published pages, collection items pages or posts), so no table of contents is written")
		return nil, nil, tocNothing, tally.err("table of contents"), nil
	}

	base := strings.TrimRight(cfg.BaseURL, "/")
	// The documents a directory entry of sequences claims leave the root's
	// groups for that folder's own outline (DR-0042 1, 2).
	plan := cfg.claimLoops(htdocs, [][]tocEntry{pages, collections, posts})
	loops := plan.loops
	pages, collections, posts = plan.rest[0], plan.rest[1], plan.rest[2]
	o := opml.New()
	o.Head.Title = tocTitle(base)
	o.Head.Modified = rssDate(clock())
	o.Body.Outline = nil
	if len(plan.rootMembers) > 0 {
		// A list file in the root folder gives the order (DR-0042 4): its
		// documents first, then the rest, alphabetically, as one run, because
		// BonBon reads only the order of the lines and groups would split it.
		for _, e := range plan.rootMembers {
			o.Body.Outline = append(o.Body.Outline, &opml.Outline{Text: e.text, URL: tocAddress(base, e.md)})
		}
		left := append(append([]tocEntry{}, pages...), collections...)
		sort.SliceStable(left, func(i, j int) bool { return nameBefore(left[i].md, left[j].md) })
		for _, e := range left {
			o.Body.Outline = append(o.Body.Outline, &opml.Outline{Text: e.text, URL: tocAddress(base, e.md)})
		}
	} else {
		if len(pages) > 0 {
			o.Body.Outline = append(o.Body.Outline, tocGroup("Pages", base, pages))
		}
		if len(collections) > 0 {
			o.Body.Outline = append(o.Body.Outline, tocGroup("Collections", base, collections))
		}
	}
	if len(posts) > 0 {
		o.Body.Outline = append(o.Body.Outline, tocPostsGroup(base, posts))
	}
	// Directory loops: one include each, shallow before deep, then the
	// sub-sites. BonBon reads includes only as direct children of the body.
	var folders map[string][]byte
	for _, l := range loops {
		o.Body.Outline = append(o.Body.Outline, loopInclude(base, l))
		data, err := loopOutline(base, l)
		if err != nil {
			return nil, nil, tocBuilt, nil, err
		}
		if folders == nil {
			folders = map[string][]byte{}
		}
		folders[l.outlinePath()] = data
	}
	// Sub-sites: one include outline each, after the groups, in the order
	// listed (DR-0015 3). Nothing is fetched.
	for _, sub := range cfg.Subsites {
		o.Body.Outline = append(o.Body.Outline, &opml.Outline{
			Type: "include", Text: sub.label(), URL: sub.tocAddress()})
	}
	src, err := xml.MarshalIndent(o, "", "\t")
	if err != nil {
		return nil, nil, tocBuilt, nil, fmt.Errorf("toc.opml: %w", err)
	}
	return []byte(xml.Header + string(src) + "\n"), folders, tocBuilt, tally.err("table of contents"), nil
}

// tocTitle is the host and path of the site's base address, as Dave Winer's
// root table of contents names his site by its host.
func tocTitle(base string) string {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return base
	}
	return u.Host + strings.TrimRight(u.Path, "/")
}

// tocAddress is base plus a slash separated path, each segment escaped.
func tocAddress(base, md string) string {
	return base + (&url.URL{Path: "/" + md}).EscapedPath()
}

func tocGroup(text, base string, entries []tocEntry) *opml.Outline {
	g := &opml.Outline{Text: text}
	for _, e := range entries {
		g.Outline = append(g.Outline, &opml.Outline{Text: e.text, URL: tocAddress(base, e.md)})
	}
	return g
}

// tocPostsGroup groups posts, held newest first and written oldest first, by
// year then month in the shape of Dave Winer's published table of contents: calendarYear and
// calendarMonth outlines with a name, and each post a leaf with text and url.
func tocPostsGroup(base string, posts []tocEntry) *opml.Outline {
	g := &opml.Outline{Text: "Posts"}
	var year, month *opml.Outline
	// Written oldest first, whatever order the caller holds them in: BonBon
	// reads the lines top to bottom for its own arrows (previous is the line
	// above), so oldest first makes them agree with ours (DR-0013 amendment).
	for i := len(posts) - 1; i >= 0; i-- {
		p := posts[i]
		if year == nil || year.Text != fmt.Sprintf("%d", p.when.Year()) {
			year = &opml.Outline{Text: fmt.Sprintf("%d", p.when.Year()), Type: "calendarYear",
				OtherAttr: opml.CustomAttrs{{Name: xml.Name{Local: "name"}, Value: fmt.Sprintf("%d", p.when.Year())}}}
			g.Outline = append(g.Outline, year)
			month = nil
		}
		label := p.when.Format("January 2006")
		if month == nil || month.Text != label {
			month = &opml.Outline{Text: label, Type: "calendarMonth",
				OtherAttr: opml.CustomAttrs{{Name: xml.Name{Local: "name"}, Value: p.when.Format("01")}}}
			year.Outline = append(year.Outline, month)
		}
		month.Outline = append(month.Outline, &opml.Outline{Text: p.text, URL: tocAddress(base, p.md)})
	}
	return g
}

// published reports whether a Markdown page exists under htdocs.
func published(htdocs, md string) bool {
	info, err := os.Stat(filepath.Join(htdocs, filepath.FromSlash(md)))
	return err == nil && !info.IsDir()
}

func (cfg *AppConfig) tocPages(htdocs string, warnf func(string, ...any), tally *failureTally) []tocEntry {
	var out []tocEntry
	for _, col := range cfg.Collections {
		if !isPagesCollection(col) {
			continue
		}
		db, err := openIfExists(col.DbName)
		if err != nil {
			tally.add(err)
			continue
		}
		if db == nil {
			continue
		}
		func() {
			defer db.Close()
			var n int
			if err := db.QueryRow(SQLHasPagesTable).Scan(&n); err != nil || n == 0 {
				return
			}
			pageRows, err := queryPageRows(db, "outputPath, inputPath")
			if err != nil {
				tally.add(fmt.Errorf("listing pages in %s: %w", col.DbName, err))
				return
			}
			seen := map[string]bool{} // two rows can make one page (index.md and index.txt)
			for _, row := range pageRows {
				tally.add(nil)
				outputPath := row.Output
				recorded := firstWithExt(row.Outputs, ".md")
				md := cfg.pageMarkdown(row.Input, recorded, outputPath)
				if outputPath == "" && recorded != "" {
					outputPath = recorded // a Markdown-only page is keyed by its Markdown
				}
				if seen[outputPath] {
					continue
				}
				seen[outputPath] = true
				if md == "" || !published(htdocs, md) {
					warnf("page %s is not listed: its Markdown %s is not published in %s", outputPath, md, htdocs)
					continue
				}
				title := pageDisplayName(row.Input)
				if doc, err := LoadCommonMark(row.Input); err == nil {
					if t := strings.Join(strings.Fields(doc.GetAttributeString("title", "")), " "); t != "" {
						title = t
					}
				}
				out = append(out, tocEntry{text: title, md: md})
			}
		}()
	}
	return out
}

func (cfg *AppConfig) tocCollections(htdocs string) []tocEntry {
	var out []tocEntry
	for _, col := range cfg.Collections {
		if col.Mode == "page-index" || (isPagesCollection(col) && col.MarkdownItems == nil) {
			continue
		}
		name := itemsMarkdownName(col.File)
		if !published(htdocs, name) {
			continue
		}
		text := strings.TrimSpace(col.Title)
		if text == "" {
			text = strings.TrimSuffix(name, "_items.md")
		}
		out = append(out, tocEntry{text: text, md: name})
	}
	return out
}

func (cfg *AppConfig) tocPosts(htdocs string, warnf func(string, ...any), tally *failureTally) []tocEntry {
	var out []tocEntry
	seen := map[string]bool{}
	for _, col := range cfg.Collections {
		db, err := openIfExists(col.DbName)
		if err != nil {
			tally.add(err)
			continue
		}
		if db == nil {
			continue
		}
		func() {
			defer db.Close()
			rows, err := db.Query(SQLTocListPosts)
			if err != nil {
				tally.add(fmt.Errorf("listing posts in %s: %w", col.DbName, err))
				return
			}
			defer rows.Close()
			for rows.Next() {
				var title, postPath, pubDate string
				if err := rows.Scan(&title, &postPath, &pubDate); err != nil {
					tally.add(dataErrorf("reading a post row in %s: %w", col.DbName, err))
					continue
				}
				tally.add(nil)
				md := mdweb.MarkdownPath(postPath)
				when, dated := parseStoredDate(pubDate)
				switch {
				case md == "":
					warnf("post %s is not listed: it has no Markdown page", postPath)
					continue
				case !dated:
					warnf("post %s is not listed: its date %q cannot be read", postPath, pubDate)
					continue
				case !published(htdocs, md):
					warnf("post %s is not listed: its Markdown %s is not published in %s", postPath, md, htdocs)
					continue
				case seen[md]:
					continue
				}
				seen[md] = true
				text := strings.Join(strings.Fields(title), " ")
				if text == "" {
					text = md
				}
				out = append(out, tocEntry{text: text, md: md, when: when})
			}
		}()
	}
	// newest first, ties by path, latest first (a blog's paths carry their dates)
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].when.Equal(out[j].when) {
			return out[i].when.After(out[j].when)
		}
		return out[i].md > out[j].md
	})
	return out
}

// openIfExists opens a collection's database, or returns nil when its file
// does not exist: looking at a collection must never create its database.
func openIfExists(dbName string) (*sql.DB, error) {
	if dbName == "" {
		return nil, nil
	}
	if _, err := os.Stat(dbName); err != nil {
		return nil, nil
	}
	db, err := sql.Open("sqlite", dbName)
	if err != nil {
		return nil, fmt.Errorf("failed to open database (%s): %w", dbName, err)
	}
	return db, nil
}

// tocNeighbours are the Markdown pages before and after one in the outline, by
// the rule of antennaApp DR-0013 5. "" means there is none.
type tocNeighbours struct {
	prev, next string
	// fromLoop is true when the neighbours come from a loop of toc.opml
	// (DR-0042 6): BonBon gives the page those arrows from the outline, so its
	// generated Markdown copy carries no urlPrev or urlNext.
	fromLoop bool
}

// tocNav maps a published Markdown page (site-relative, slash separated) to its
// neighbours in the table of contents.
type tocNav map[string]tocNeighbours

/** buildTOCNav works out the previous and next post of every post the table of
 * contents lists (antennaApp DR-0025). Posts are listed newest first, so
 * previous is the older post, which is the next line down, and next is the
 * newer one: the convention of Dave Winer's explicit urlPrev and urlNext, and
 * the reverse of the line order. The ends wrap, as BonBon's do (antennaApp
 * DR-0040): the oldest post's previous is the newest post and the newest
 * post's next is the oldest; a single post has none. Pages
 * and collections have none: file-name order is not a sequence. A declared
 * sequence (DR-0026) is applied on top of this by computeTOCNav.
 *
 * Parameters:
 *   posts ([]tocEntry) — the posts, newest first
 *
 * Returns:
 *   tocNav — the neighbours of each listed post
 *
 * Example:
 *   nav := buildTOCNav(posts)
 */
func buildTOCNav(posts []tocEntry) tocNav {
	nav := tocNav{}
	for i, p := range posts {
		var n tocNeighbours
		if len(posts) > 1 {
			n.prev = posts[(i+1)%len(posts)].md            // older; the oldest wraps to the newest
			n.next = posts[(i+len(posts)-1)%len(posts)].md // newer; the newest wraps to the oldest
		}
		nav[p.md] = n
	}
	return nav
}

// computeTOCNav reads the same pages and posts GenerateTOC lists and returns
// their neighbours. It is quiet: GenerateTOC does the warning. A database that
// cannot be read gives no arrows at all, not wrong ones.
func (cfg *AppConfig) computeTOCNav() tocNav {
	htdocs := cfg.Htdocs
	if htdocs == "" {
		htdocs = "."
	}
	quiet := func(string, ...any) {}
	tally := &failureTally{}
	pages := cfg.tocPages(htdocs, quiet, tally)
	posts := cfg.tocPosts(htdocs, quiet, tally)
	if tally.err("table of contents") != nil {
		return nil
	}
	collections := cfg.tocCollections(htdocs)
	// The loops of toc.opml (DR-0042): what a directory entry or a list file
	// orders gets arrows in that order, wrapping at the ends; the posts no loop
	// claims keep the chronological ones (DR-0025, DR-0040).
	plan := cfg.claimLoops(htdocs, [][]tocEntry{pages, collections, posts})
	nav := buildTOCNav(plan.rest[2])
	for md, n := range cfg.loopNeighbours(plan) {
		nav[md] = n
	}
	// A document a list file places in a sequence of another folder (a series
	// of posts) takes that sequence's neighbours instead (DR-0026 5, DR-0042 5);
	// a page in no sequence has none (DR-0025 2).
	skip := func(info sequenceInfo, md string) bool {
		if info.Sequence.isDir() {
			return true // a directory entry is a loop now
		}
		folder := path.Dir(path.Clean(strings.TrimPrefix(info.Sequence.Path, "/")))
		if folder == "." {
			folder = ""
		} else {
			folder += "/"
		}
		owner, ok := plan.owner[md]
		return ok && owner == folder
	}
	for md, n := range cfg.sequenceNeighbours(htdocs, append(append([]tocEntry{}, pages...), posts...), skip) {
		nav[md] = n
	}
	return nav
}

// attachNav gives doc the site's neighbours, for the page or post at from (its
// output path or post path), so its HTML can show previous and next when its
// front matter names none. It does nothing outside generate, which is what
// computes them.
func (cfg *AppConfig) attachNav(doc *CommonMark, from string) {
	if cfg.tocNav == nil {
		return
	}
	doc.Nav, doc.NavFrom = cfg.tocNav, mdweb.MarkdownPath(from)
}

// relativeMarkdownPath writes the path of the Markdown page to, relative to
// the folder of the Markdown page from; both are site-relative and slash
// separated. A link written this way is what the .md-to-.html rewriting of
// DR-0007 expects.
func relativeMarkdownPath(from, to string) string {
	rel, err := filepath.Rel(filepath.FromSlash(path.Dir(from)), filepath.FromSlash(to))
	if err != nil {
		return to
	}
	return filepath.ToSlash(rel)
}
