
# TODO

Ideas, not quite a roadmap


## Release 0.1.0 blockers


## Bugs

- [x] The antenna site's `toc.opml` skipped aggregations in BonBon's arrows. Cause (2026-12-06): no entry was skipped by address; every address answered 200. The order was wrong: `toc.opml` listed the collections in `antenna.yaml` order, `index.md` in the author's curated order. Fixed by antennaApp DR-0042: `sequences: [{path: index.md}]` makes `toc.opml` and the HTML arrows follow `index.md`. Add that line to the antenna site's `antenna.yaml` and regenerate.
- [x] A pages collection with no item to show writes no `pages.html`, and a stale one is removed (2026-12-06; DR-0034 5 applied to the pages collection). Test `TestEmptyPagesCollectionWritesNoPagesHTML`. Reproduced on a copy of the antenna site, which has five pages and no items.
- [x] Built 2026-11-25 (antennaApp DR-0037, uncommitted); checked on a copy of the antenna site: root-relative `href`/`src` in the four `_items.html` files 0 after, stored items unchanged. Original report: root-relative links and images in harvested item bodies are kept as written, so they resolve against the antenna site, not the site the item came from, and break. Found 2026-11-23 on the antenna site (v0.2.0): `columns_items.html` has 94 such links (`/images/bluecore-editor.png`, `/2026/08/02/games-at-the-press-of-a-button-the-rip-o-bot/`), `pacific_items.html` 21 (`/ascc-career-fair`, `/behavioral-health`), `retro_computing_items.html` 12, `writing_items.html` 2. The same holds in `*_items.md` and, if the feed carries the HTML, in `STEM.xml`. Wanted: when rendering an item, resolve a relative `href` or `src` (root-relative, and page-relative) against the item's `link` (or the feed's `xml:base` when it has one), in the HTML and the items Markdown; leave absolute, `mailto:`, `#fragment` and `data:` URLs alone. Decide whether the stored item keeps the original text and only the rendering rewrites it (as the `source:markdown` front matter fix does). Needs a record first, since it changes what readers see for every collection. Reproduce through `harvest` and `generate` with a feed whose item body has `<img src="/images/x.png">` and a link `/a/b`, not by calling the renderer alone.

- [x] Front matter of a harvested post's `source:markdown` showed in the item text of `columns.html` and `columns_items.md`; stripped at render time (2d58c51, 2026-11-23). `columns.xml` keeps the source as harvested.
- [x] `antenna unpage` exits 1 when no page record matches the path (was 0; DR-0003). Test `TestRun_UnpageNoMatchIsNegative`. (2026-11-20)

- [x] The skip link class is `skip-link` (code, CSS, tests and DR-0002 all agree); no rename needed. (2026-10-05)
- [x] On aggregated pages the skip link jumped to the footer. `<main id="main-content">` is now `tabindex="-1"` so focus moves into it; checked on the live-site copy. Fixed in cc28293. (2026-10-05)

## Up Next

- [ ] A Markdown rendering for a page-index collection's page (`mode: page-index`, STEM.html), so its HTML page can declare a Markdown alternate. Today it has none (found 2026-12-06 on a fresh site). Probably a short list of links written beside the page; needs a record first.
- [ ] Decide whether the pages collection's page (`pages.html`, the blog's listing of posts) should declare a Markdown alternate by default. It does with `markdownItems: true`; the default is off because DR-0008 left the pages collection out. Turning it on by default adds a `pages_items.md` to every existing site on its next generate.
- [ ] Write `/.well-known/cmarkfind.json` when the site publishes a cmarkfind index: a small JSON object, `{"index": "/cmarkfind/manifest.json"}`, a same-origin path (or address) of the index's `manifest.json`, beside `toc.opml` and `bonbon.json`. cmarkfind's `indexer discover` reads it and, when it is absent, tries `/cmarkfind/manifest.json` at the site root, so a site that publishes there needs no file. Nothing goes in `toc.opml` (BonBon's author moved site settings out of the head). Needs an antennaApp record when built; cmarkfind DR-0017 (proposed) has the file's rules. Not before cmarkfind's Phase 7 is built.
- [ ] Write a `search` key in `/.well-known/cmarkfind.json` when a site names a search service (an `http(s)` address or absolute path of an OpenSearch description; it may be another origin), and `urlSearch` through the `bonbon` mapping already there. Defined by cmarkfind DR-0019 (proposed); read by markdownweb DR-0005 (proposed). Needs an antennaApp record when built.

- [ ] Review Dave Winer's RSS Chat, https://github.com/scripting/rss.chat, see what features could be encorporated into AntennaApp to support the RSS oriented chat that Dave has talked about. This would be targeted at an eventual v0.3.x release. It can start as an experimental feature in v0.2.x.

- [x] Built 2026-11-25 (antennaApp DR-0038, uncommitted): the status table `harvest_log` and the end-of-harvest warning. Left, for a later record: a command that lists failing feeds, a flag that skips them, and a command that prunes them from the Markdown feed list (dry run by default). Original request: when we harvest, we need a table that keeps track of the feeds' HTTP status response. Then when a feed isn't available for some threshhold over a defined time period a warning at the end of the harvest can be shown for the feeds that fall into that category. There could be an automatic flag to stop trying to havest the failing feed or another command to auto-prune the feed from the related Markdown feed list.
- [x] A way to remove a page completely: `antenna prune [-w] [-all]` removes the pages whose source is gone, with their recorded outputs; dry run by default (antennaApp DR-0028, built 2026-11-23). `unpage` is unchanged. Left: interactive-mode guide for `prune`.

- [x] A cap on the items each feed shows: `max_items_per_feed` (absent or 0 is no cap; `antenna init` writes 1000) and `feed_limits` by feed address in antenna.yaml; hides, never deletes; `generate` warns when a feed is cut (antennaApp DR-0039, built 2026-11-25, uncommitted). Left: `validate` reporting a `feed_limits` address no feed list holds.
- [ ] Leaner item markup on aggregated pages. Measured on the Pacific page (5.9 MB, 4,374 items): `data-link` repeats the footer `href` (524 KB; `modules/article_collapse.js` of the antenna site reads it for the domain badge) and `data-pagefind-filter` is 716 KB (pagefind is commented out in the antenna site's `website.bash`). Needs a record; the site's scripts change with it. Wanted by the author, not yet decided.

- [ ] Deprecate the `pages.outputPath` column (antennaApp DR-0024 10), in steps. Done: `outputs` authoritative and `outputPath` a mirror (v0.1.1); help and `pages` manual say it will stop being written; the deprecation is in the Unreleased notes in CHANGES.md (copy it into codemeta.json `releaseNotes` at release prep). Left: a later release stops writing it and fills field 2 of `antenna pages` from `outputs`; dropping the column is a major-version decision.

### BonBon and the Markdown web (built on branch `bonbon`, not yet merged)

BonBon (https://github.com/scripting/bonBon/) is Dave Winer's browser whose native format is Markdown. Design brief, plan and records are in agents/projects/antennaApp/ (DR-0007 to DR-0014). User documentation: `antenna help markdown-web`.

- [ ] Does the page verb need to format/add front matter links for supporting BonBon?

- [x] Phase 1 (DR-0007): `.md` links become `.html` in HTML output, with a warning for a link to a file antenna does not render.
- [x] Collections get a Markdown rendering of their items, `STEM_items.md`, declared as the HTML page's alternate (DR-0008).
- [x] BonBon front matter: `link`, `urlPrev`, `urlNext`, `rightMarginImage`, RSS-form dates, `{{page.NAME}}` macros (DR-0009).
- [x] `antenna preview` serves `.well-known`, the Markdown and OPML types, Accept negotiation and Content-Location (DR-0010, DR-0012).
- [x] Deterministic output: a generated file is rewritten only when its content changes (DR-0011).
- [x] `antenna generate` writes `.well-known/toc.opml` (Pages, Collections, Posts oldest first); previous and next come from it (DR-0013).
- [x] `bonbon.json` is not written by default (DR-0014); an optional `bonbon` mapping in `antenna.yaml` writes it (DR-0015, built 2026-11-20).
- [x] `subsites` in `antenna.yaml`: include outlines in the site's `toc.opml` for other Markdown sites on the host (`/antenna`, `/opml`, `/cmarkbrowser`), one level, absolute http(s) addresses, no network (DR-0015, built 2026-11-20). Left: a check command that asks whether each sub-site's toc answers; finding sub-sites by scanning htdocs; sub-sites' sitemaps in the sitemap index.
- [x] `subsites` for opml and cmarkbrowser added to the root rsdoiel.github.io `antenna.yaml` (blog repo, branch bonbon, e8242624, 2026-11-20). [ ] Add `antenna` once its own site publishes `.well-known/toc.opml` (it 404s today: generate it with the BonBon build, commit, push).
- [x] The `bonbon` branch is merged to `main` (fast-forward, 2026-11-20); not released, v0.0.28 stays the last release. The blog repo's `bonbon` branch is not merged to its `main` yet.
- [ ] Before merging `bonbon` to `main`: code review of the branch; restore the blog test repo's `base_url: https://rsdoiel.github.io` and drop `host:`; the blog's toc needs an include (antenna writes none).
- [x] `antenna generate` with no `base_url` warns and leaves an existing `.well-known/toc.opml` in place; decided 2026-11-23 to keep that (a hand-written file would otherwise be deleted, and nothing can regenerate it without a `base_url`). DR-0013 still removes the file only when there is nothing to list.
- [x] RSS generation no longer stops at the first unreadable item row: `generate` writes the feed (and the OPML) from the readable rows and exits 65 with the counts, as HTML and items.md do (2026-11-23). Left: `antenna rss` / `post` (post.go) still return the error and write no feed for a bad row.
- [x] `blogit` adds `pubDate` (RSS form, local numeric offset) and a `title` from the first heading to the post's copy, so a blogit post is published and in the toc (DR-0016, built 2026-11-20).
- [x] `antenna validate [-json] [-online] [PATH]` built (DR-0017, 2026-11-20): 14 file checks, 7 site checks, `-online` for sub-sites; plain and JSON output, exit 0/1/2/66/78. Checked on the real blog repo: 306 warnings, 281 of them `link-html` (the migration backlog), 7 genuine `link-missing`, 16 `raw-html`, 2 `no-title`. Left: a way to silence a code (the codes are stable), `validate` of `_items.md` links, an ODT source reported as info.
- [x] `antenna migrate-links [-w] [PATH]` built (DR-0017 7-9, 2026-11-20): dry-run diff by default, `-w` writes; only destinations change (CRLF and front matter kept); inline, angle-bracket and reference-definition links; a collection names its items Markdown or is left and reported. Trial on a copy of the blog: 281 links in 33 files (equals `validate`'s link-html), `validate` then finds none, a second run says nothing to migrate, and regenerating gives the same HTML (one cosmetic `./series/index.html` to `series/index.html`). Not done: destinations containing spaces or unbalanced parentheses unless in angle brackets, links written as raw `<a href>`, an absolute link to the site's own address (reported by `validate`, not rewritten).
- [x] A date with a zone keeps it when stored (RFC 3339 with the offset), so a post made at 21:30 Pacific stays on its day in `toc.opml`, the feeds and the page; `blogit` uses the process time zone, `TZ` overrides it (DR-0018, 2026-11-20).
- [x] "Markdown-clean" check: already built in DR-0017 as `validate` findings `raw-html` (script, style, svg, iframe, any raw tag) and `image-type` (not PNG, JPEG, GIF or WebP); tests in validate_body_test.go. Checked 2026-11-23. Not covered: `javascript:` links, CSS in front matter.
- [x] Harvest from BonBon sites: discover a site's feed from the address listed (feed, toc `rss` outline, HTML autodiscovery, common paths), store it in `channels.discovered_link`, and respect `robots.txt` (antennaApp DR-0030, built 2026-11-23, uncommitted). A feed made from a `toc.opml`, a sitemap or a page of links, and search, are not antenna's job in this release (a later tool; cmarkfind); notes in agents/projects/antennaApp/design/harvest-for-search-note.md.
- [ ] Harvest: a site whose root `toc.opml` is only an `include` (https://dave.writersweb.org/) has no feed to find at the root; its feed is in the included folder (`/scripting/rss.xml`). Listing the folder works. Whether discovery should probe each include's folder (up to eight requests per include) is deferred to a later release (decided 2026-11-23).
- [ ] Harvest: `antenna help harvest` in interactive mode (`guideHarvest`) does not mention site addresses.
- [x] A Markdown-only collection mode: `html: false` on a collection (antennaApp DR-0031, built 2026-11-23, uncommitted). Left: a Markdown-only sub-site (DR-0027 rewrites `.md` links into a `subsites` path to `.html`, which such a sub-site does not have); a site-wide default for `html`.
- [x] Textcasting alignment (https://textcasting.org/, antennaApp DR-0029, built 2026-11-23): titles optional (no invented heading; thematic break and link line in `_items.md`), links and styling for description-only items, name-only authors as `dc:creator`, `isPermaLink="false"`. Enclosures, length and edits needed no change.
  - [ ] Pass through feed elements antenna does not itself use (an item's other extension elements are not stored). Needs a new column and a rule per namespace; count what the live feeds carry first, then a record.
  - [ ] DR-0029 consequences should say that an untitled item in `_items.md` starts at a `---` line (found when reading the real output; the record is accepted, so the author decides whether to amend it).
- [ ] Re-read https://this.how/standards/ (rules for standards-makers) when writing the next design brief.


## Modernization (2026-11-16)

To match the workspace standard (knowledge and opml are the models; Go 1.27.3 across repositories). Do one repository at a time; run the tests and `make -n release` after each step.

- [x] Go 1.27.3: change `go 1.26.4` in go.mod, the `Go >=` lines in codemeta.json, README.md and INSTALL.md; run `go mod tidy`, `go vet ./...` and the tests.
- [x] Makefile: add `generate` (cmt for version.go, CITATION.cff, about.md, installers); make `build` stop running cmt. Model: opml/Makefile.
- [x] Makefile: add `check-release` and make `release` run `generate` then `check-release`.
- [x] Makefile: add `check-go-version` (go.mod, codemeta.json and the Go in use agree); `check-release` calls it.
- [x] Drop the armv7l target and 32-bit Pi wording (dropped 2026-10-27).
- [x] publish.bash/publish.ps1: take knowledge's checked versions (a failed pull no longer publishes nothing silently).
- [x] release.bash: matches fountain's apart from the generated-by header.
- [x] release.ps1: take knowledge's (existing-draft check, checksums).
- [x] website.mak, page.tmpl, add-col-scope.lua, website.ps1: take knowledge's (check `NO_PUBLISH` and nav links).

- [x] ODT support removed (antennaApp DR-0032, 2026-11-23, uncommitted). Open: whether `antenna stylefrom` should stop accepting `.odt` (it uses the separate `stylefrom` package).

## GitHub

- [x] issue #29 The keywords in the front matter are not mapping into categories in the RSS feed
      Closed 2026-12-06: the post stored only `categories`; `keywords`, which the help documents as the list of tags, never reached the feed. The feed now carries both, merged (`categories` first, then the `keywords` not already there, compared without case). Tests `TestKeywordsBecomeFeedCategories`, `TestAKeywordsStringIsOneCategory`. A post already stored gets its categories the next time it is posted.
- [ ] issue #3 Document what is needed to regenerate an Antenna instance when using version control, document the trade offs
- [ ] issue #4 Document how to "theme" a Antenna App site
      Theming would be a combination of the collection YAML describing how to be build aggregate page but it also includes CSS and JavaScript. This needs to be illustrated such that people with visual design skills can see how to make an Antenna App site look good.
- [ ] issue #12 respond action
      I've been thinking about the post, <https://climbtothestars.org/archives/2025/09/10/rebooting-the-blogosphere-part-1-activities/> by Stephanie Booth and Dave Winer's recent efforts with WP. While I think all the contexts that Stephanie brings up are relevent to writing (at least how I think about writing) I think they all can travel over RSS 2.0.  I don't really think more is needed.

      My focus remains on asynchronous, offline friendly, web presence we owned and can choose to share between private, semi-public and public internet/web contexts. Antenna is important in demonstration of that possibility. When I think about the contexts that Booth brings up my approach of post and page seem a little minimal. The missing element in post is that I have to manually past and linking in the URL to the thing I am responding to. This does, as Booth points out, introduce a level of friction in the writing process. 

      If I was writing in a web browser this context is more clear, a small textarea element versus a large one. But I don't like the editor being forced into my browser. I have better writing tools and are faster and run with much less hardware requirements. Antenna will run on a Pi Zero, just need a keyboard, small screen and power supply. 

      A respond action will work similar to post (could share most of the same code)  but would include the URL of the thing I'm responding to. I still wind up cutting and pasting the URL into the command line but I wouldn't necessarily need to manually linking in the Markdown. I could also use it to prepopulate the front matter which would lower the cognitive friction between getting to the writing and versus managing metadata.

      If I have a response action, the link or GUID in the collection's database maybe enough to create simple threading. Might need to further enhance the items table.
- [ ] issue #14 Easier management of a generator config
      The various HTML parts described in the HTML page generators  can often be expressed as Markdown (e.g. a list of links for the nav element). It makes sense that you should be able to edit a short Markdown document for that element and use the to set the attribute in the page generator  YAML. Here is an example of setting the footer element from a Markdown document.

      ~~~
      antenna set-footer footer.md
      ~~~

      Markdown can be used to set header, nav, footer, top of section, bottom of section.

      For the head elements, meta, link and script, I could use an interactive approach similar to CMTools.
- [ ] issue #18 Add support for text fragment URLs in Markdown pre-processor and feed generation
      Text fragment URLS are now widely support by evergreen web browser. A Markdown pre-processor could check links encountered for a text fragment syntax and then automatically retrieve the text and embed as a blockquote in the Markdown generated.  This make it easier to write blog posts that were responding to another site's content.  

      Pages the included text fragment links could then be aggregated into their own feeds. A "commented_on.xml" RSS feed. That way people who want to interact with your blog could follow that feed to know when you commented one something.

      Another approach would be to write some JavaScript that inspected the anchor elements for text fragment URLs then inject block quoted text contents based on the links. That could run pretty slow though given network distances and response times.

      Need to think through how this should be integrated.
- [ ] issue #19 Implement archival feed support (RFC 5005)
      The default feeds can follow the default filter configuration. I need to create archival feeds for the collection. They should follow RFC 5005, , https://datatracker.ietf.org/doc/html/rfc5005.

      I need to review the RFC before implementing so I implement the chaining of RSS files correctly (similar to chains of sitemaps). I need to look at Alex Schoderer's blog, https://elmc.at/mapping-the-blogosphere/ and  https://alexschroeder.ch/view/2026-01-02-xobaque

      I think these are interesting ideas to move things forward.
- [ ] issue #20 Markdown rendering to HTML assumes math mode
      I was getting a odd interpretation of dollar signs. I think I have the math mode stuff turned on by default and that is why I need to escape the dollar signs.  I need to remove that option but figure out a nice way to turning it back on if I happen to write something in Markdown that needs to expression Math equations.

      Take a look at [glow](https://github.com/charmbracelet/glow), it is a nice terminal Markdown render and see what they are using.
- [x] issue #23 RSS guid is written as cid://..., not a valid permalink
      Closed 2026-12-06: `rss.go` writes `isPermaLink="false"` for a `cid://` guid (DR-0029) and keeps the guid text, so item identity is unchanged. What is left is the W3C validation in #24.
      WriteItemRSS writes `<guid>cid://GUID</guid>` with no `isPermaLink` attribute. RSS 2.0 treats a guid without `isPermaLink="false"` as a permalink URL, and `cid://https://...` is not one, so a validator will probably flag it.

      Open question: adding `isPermaLink="false"` is the minimal fix, but any change to the guid text changes item identity for readers that key on it, and they may show old items as new. Decide whether to keep the `cid://` prefix and only add the attribute.

      Found while closing #22 (874b4b8). Not yet confirmed against the W3C validator.
- [ ] issue #24 Validate generated feeds with the W3C feed validator
      After #22 all feeds in a copy of the live site parse as well-formed XML and Thunderbird loaded Columns, North America and Science and Technology. A conformance check against https://validator.w3.org/feed/ has not been done: it cannot reach localhost, so the feeds must be on a public address or pasted in with Validate by Direct Input.

      Do this for a few feeds, including one with enclosures (north_america.xml) and one without, and record the warnings (see the guid issue). Also worth a note in the docs on how to validate feeds from a local preview.
- [ ] issue #25 Duplicate items in a collection database share a guid
      In a copy of the live site, north_america.xml has 1,314 items but 1,308 unique guids; Thunderbird showed 1,308. Examples: Electrek `?p=486235` and `?p=485858` each appear twice, with slightly different titles and dates. The source article was apparently harvested twice, probably after the publisher changed its link or title, and the items table keys on link, not guid.

      Decide how harvest should treat a repeated guid: update the existing row, or keep both. Readers already collapse by guid, so today the extra rows only inflate the feed.

      Separately, Columns lost 1 item and Science and Technology lost 4 in Thunderbird and the cause is not known; their guids are unique.
- [x] issue #27 page.tmpl skip link uses class visually-hidden, which has no CSS
      Closed 2026-12-06: `visually-hidden` is defined in `css/site.css` with a focus exception, so the link was hidden until focused. Fixed what was real: the link text is "Skip to main content" and `#main-content` has `tabindex="-1"` (`TestDocsTemplateSkipLink`). The class name stays; generated sites use `skip-link` and the docs site uses its own stylesheet.
      `page.tmpl` (the pandoc template for the project's own docs site, built by `website.mak`) writes the skip link as `<a href="#main-content" class="visually-hidden">skip to main content</a>`. Generated sites use `class="skip-link"` everywhere (html.go, generator.go, css.go, DR-0002). Nothing in this repo defines `visually-hidden`, so on the docs site the link is probably always visible and never hidden until focused.

      Fix: use `skip-link` and make sure the docs site stylesheet defines it, or define `visually-hidden` with a focus-visible exception. Also check that the docs pages' `<main>` gets `tabindex="-1"`, as generated pages do since cc28293.

      Also, the link text there is lower case (`skip to main content`) where generated pages use `Skip to main content`.
- [ ] issue #28 rss.chat is interesting, how does it related to antennaApp's feed oriented CMS approach
      I need to review Dave Winer's rss.chat and see where Antenna App fits in with it. I think the pieces are there in Antenna App are ready there's the concept of integrating URLs that hold a copy link, there's the concept of a post and hooks for a reply process. I need to review what rss.chat is doing to make sure I interoperate with it.

## GitHub

- [x] issue #30 Markdown Web Support for HTML rendering
      Closed 2026-12-06: antenna writes `<link rel="alternate" type="text/markdown">` in every HTML page it generates (a page, a post, a collection's items page), naming the right Markdown for each. A line in the theme YAML cannot do this: its link list is copied into every page (`validate` warns, `alternate-static`). Measured: 20 of 20 pages on the antenna site; on the blog copy 181 of 186, the other five being hand-written pages and the pages collection's `pages.html`. An existing site needs a new `generate`, not a theme change. Two outputs have no Markdown rendering: see the two items under "Up Next". Documented in `antenna help markdown-web`.
      In the Markdown Web you can pass someone an HTML URL and if that page has a link relation of alternative pointing
      at the Markdown version of the page the BonBon and other Markdown Web browsers will take advantage of it to
      rendering the Markdown version in the browser. Antenna Pages should support that. For existing sites that
      probably means an update to the page's theme but when generating the default theme that should automatically
      be included in the head element secetion of that YAML describing how to build the page.
- [ ] issue #3 Document what is needed to regenerate an Antenna instance when using version control, document the trade offs
- [ ] issue #4 Document how to "theme" a Antenna App site
      Theming would be a combination of the collection YAML describing how to be build aggregate page but it also includes CSS and JavaScript. This needs to be illustrated such that people with visual design skills can see how to make an Antenna App site look good.
- [ ] issue #12 respond action
      I've been thinking about the post, <https://climbtothestars.org/archives/2025/09/10/rebooting-the-blogosphere-part-1-activities/> by Stephanie Booth and Dave Winer's recent efforts with WP. While I think all the contexts that Stephanie brings up are relevent to writing (at least how I think about writing) I think they all can travel over RSS 2.0.  I don't really think more is needed.

      My focus remains on asynchronous, offline friendly, web presence we owned and can choose to share between private, semi-public and public internet/web contexts. Antenna is important in demonstration of that possibility. When I think about the contexts that Booth brings up my approach of post and page seem a little minimal. The missing element in post is that I have to manually past and linking in the URL to the thing I am responding to. This does, as Booth points out, introduce a level of friction in the writing process. 

      If I was writing in a web browser this context is more clear, a small textarea element versus a large one. But I don't like the editor being forced into my browser. I have better writing tools and are faster and run with much less hardware requirements. Antenna will run on a Pi Zero, just need a keyboard, small screen and power supply. 

      A respond action will work similar to post (could share most of the same code)  but would include the URL of the thing I'm responding to. I still wind up cutting and pasting the URL into the command line but I wouldn't necessarily need to manually linking in the Markdown. I could also use it to prepopulate the front matter which would lower the cognitive friction between getting to the writing and versus managing metadata.

      If I have a response action, the link or GUID in the collection's database maybe enough to create simple threading. Might need to further enhance the items table.
- [ ] issue #14 Easier management of a generator config
      The various HTML parts described in the HTML page generators  can often be expressed as Markdown (e.g. a list of links for the nav element). It makes sense that you should be able to edit a short Markdown document for that element and use the to set the attribute in the page generator  YAML. Here is an example of setting the footer element from a Markdown document.

      ~~~
      antenna set-footer footer.md
      ~~~

      Markdown can be used to set header, nav, footer, top of section, bottom of section.

      For the head elements, meta, link and script, I could use an interactive approach similar to CMTools.
- [ ] issue #18 Add support for text fragment URLs in Markdown pre-processor and feed generation
      Text fragment URLS are now widely support by evergreen web browser. A Markdown pre-processor could check links encountered for a text fragment syntax and then automatically retrieve the text and embed as a blockquote in the Markdown generated.  This make it easier to write blog posts that were responding to another site's content.  

      Pages the included text fragment links could then be aggregated into their own feeds. A "commented_on.xml" RSS feed. That way people who want to interact with your blog could follow that feed to know when you commented one something.

      Another approach would be to write some JavaScript that inspected the anchor elements for text fragment URLs then inject block quoted text contents based on the links. That could run pretty slow though given network distances and response times.

      Need to think through how this should be integrated.
- [ ] issue #19 Implement archival feed support (RFC 5005)
      The default feeds can follow the default filter configuration. I need to create archival feeds for the collection. They should follow RFC 5005, , https://datatracker.ietf.org/doc/html/rfc5005.

      I need to review the RFC before implementing so I implement the chaining of RSS files correctly (similar to chains of sitemaps). I need to look at Alex Schoderer's blog, https://elmc.at/mapping-the-blogosphere/ and  https://alexschroeder.ch/view/2026-01-02-xobaque

      I think these are interesting ideas to move things forward.
- [ ] issue #20 Markdown rendering to HTML assumes math mode
      I was getting a odd interpretation of dollar signs. I think I have the math mode stuff turned on by default and that is why I need to escape the dollar signs.  I need to remove that option but figure out a nice way to turning it back on if I happen to write something in Markdown that needs to expression Math equations.

      Take a look at [glow](https://github.com/charmbracelet/glow), it is a nice terminal Markdown render and see what they are using.
- [ ] issue #24 Validate generated feeds with the W3C feed validator
      After #22 all feeds in a copy of the live site parse as well-formed XML and Thunderbird loaded Columns, North America and Science and Technology. A conformance check against https://validator.w3.org/feed/ has not been done: it cannot reach localhost, so the feeds must be on a public address or pasted in with Validate by Direct Input.

      Do this for a few feeds, including one with enclosures (north_america.xml) and one without, and record the warnings (see the guid issue). Also worth a note in the docs on how to validate feeds from a local preview.
- [ ] issue #25 Duplicate items in a collection database share a guid
      In a copy of the live site, north_america.xml has 1,314 items but 1,308 unique guids; Thunderbird showed 1,308. Examples: Electrek `?p=486235` and `?p=485858` each appear twice, with slightly different titles and dates. The source article was apparently harvested twice, probably after the publisher changed its link or title, and the items table keys on link, not guid.

      Decide how harvest should treat a repeated guid: update the existing row, or keep both. Readers already collapse by guid, so today the extra rows only inflate the feed.

      Separately, Columns lost 1 item and Science and Technology lost 4 in Thunderbird and the cause is not known; their guids are unique.
- [ ] issue #28 rss.chat is interesting, how does it related to antennaApp's feed oriented CMS approach
      I need to review Dave Winer's rss.chat and see where Antenna App fits in with it. I think the pieces are there in Antenna App are ready there's the concept of integrating URLs that hold a copy link, there's the concept of a post and hooks for a reply process. I need to review what rss.chat is doing to make sure I interoperate with it.
- [x] issue #29 The keywords in the front matter are not mapping into categories in the RSS feed
      Closed 2026-12-06: the post stored only `categories`; `keywords`, which the help documents as the list of tags, never reached the feed. The feed now carries both, merged (`categories` first, then the `keywords` not already there, compared without case). Tests `TestKeywordsBecomeFeedCategories`, `TestAKeywordsStringIsOneCategory`. A post already stored gets its categories the next time it is posted.

