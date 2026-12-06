%antenna(7) user manual | version 0.2.2 8454e0e
% R. S. Doiel
% 2026-11-26

# NAME

configuration

# DESCRIPTION

antenna uses configuration files to control its behavior.

# ANTENNA.YAML (main configuration)

port
: (optional, default: 8000) localhost port for preview

host
: (optional, default: localhost) host name for preview

htdocs
: (optional, default: ".") directory for generated HTML/RSS

generator
: (optional, default: page.yaml) default page generator YAML

userAgent
: (optional, default: antenna/VERSION HASH) the User-Agent harvest sends with
  every request, so a site can tell who is asking; name yourself and say where
  to read about you, for example "my-planet/1.0 (+https://example.org/about)".
  Empty or missing means the default

base_url
: (optional) the address the site is published at, with no trailing slash.
  The feeds, the sitemap and the table of contents (.well-known/toc.opml) are
  made from it; without it the table of contents is not written

author
: (optional) the site-wide author. A page's generated Markdown (antenna page
  SOURCE OUTPUT.md) and the site's own posts in the collection page get it
  when they have no author of their own; an author in the document wins, and
  harvested items never get it. antenna validate does not suggest an author
  for a file when this is set

descriptionMax
: (optional, default: 300) the longest description antenna validate accepts
  before it suggests a shorter one; 0 turns that check off. A negative or
  non-numeric value is a configuration error (exit 78)

sequences
: (optional) the orders in which BonBon and the HTML pages step through the
  site. A list of entries, each with path (required) and order (optional).
  A path ending in / is a directory and a closed loop: generate writes the
  folder's own table of contents, FOLDER/.well-known/toc.opml, with every
  page, post and collection items page listed under the folder, however deep,
  in order name (the default, by file name, ignoring case), date (oldest
  first, by pubDate or datePublished) or date-desc, and an include outline
  for it in the root table of contents. A document belongs to the loop with
  the longest path that contains it, so blog/ and blog/2026/ can both be
  loops; a folder that is a prefix of another is listed first because BonBon
  takes the last include that matches. Arrows loop inside the loop and wrap at
  its ends.
  A path ending in .md is a list file; it takes no order. It orders the loop
  of the folder it sits in: its own page first, then the documents it links in
  that folder, in document order, each once, then the rest of the folder in
  the folder's order. A list file in a folder with no entry makes that folder's
  loop when it links at least one document there. A list file in the root
  folder orders the root table of contents as one run (the rest follows
  alphabetically), and the collections' items pages it links are members. A
  link to a document outside the list file's folder is not part of the folder's
  loop; a post that a list file in another folder places in a series gets that
  series' neighbours, first sequence listed first, with no wrap.
  A loop's order is in toc.opml, which BonBon reads, so the generated Markdown
  copy of a member has no urlPrev or urlNext; the HTML shows the same arrows.
  Nothing is ever written to your own Markdown. A missing path, an unknown
  order, an order on a list file, an entry with no path, a path listed twice, a
  path that leaves the site, or a directory that is also a subsites folder is a
  configuration error (exit 78); antenna validate warns about a path that is
  not there, a loop outline that is missing, out of date or no longer declared,
  and a list file link that is not a stop.

subsites
: (optional) other Markdown sites on the same host, so this site's table of
  contents can point at them. A list of objects, each with url (required: the
  sub-site's root, an absolute http or https address with a host, no query or
  fragment) and title (optional label). generate writes one include outline
  per entry, after the pages, collections and posts, in the order listed, at
  url/.well-known/toc.opml. BonBon asks only the root of a host for a table of
  contents and follows an include to reach a sub-site, so a host with several
  sites lists them here in the root site's antenna.yaml. Write the address as
  the sub-site's own pages are published (same scheme and host). Nothing is
  fetched: generate does not check that a sub-site exists. A missing or
  relative url, a duplicate, or an entry that is not a list of objects is a
  configuration error (exit 78).
  A relative .md link in a page or post that points into a sub-site on this
  host (one whose url has a path and the same host as base_url) is written
  into the HTML as the sub-site's .html page of the same name, for example
  /antenna/index.md becomes /antenna/index.html, with no warning. A sub-site
  is taken to publish an .html page beside each .md page.

bonbon
: (optional) the content of .well-known/bonbon.json, a mapping of keys to
  values. When it has at least one key, generate writes the file (a JSON object,
  keys sorted), and rewrites it only when it changes. BonBon reads three keys
  and only as strings: urlSearch, urlUpdateSocket and urlMirrorOf; any other key
  is written as given and ignored by BonBon today. A known key that is empty or
  not a string draws a warning, because BonBon keeps an empty one and a search
  then goes to a broken address: leave a key out instead of blanking it. With
  no bonbon setting antenna writes no file and never removes one, so a file
  you wrote by hand is safe; if you take the setting out, delete the file
  yourself. antenna runs no search or update service; see
  antenna help markdown-web

max_items_per_feed
: (optional) how many of its newest items one feed may show in a collection's
  HTML page, items Markdown and RSS feed. With no setting, or 0, there is no cap;
  antenna init writes 1000 into the antenna.yaml it creates, and leaves a file
  that exists as it is. A whole number of 0 or more, else a configuration error
  (exit 78). The items stay in
  the database: the cap only hides the older ones when the pages are made, so
  raising it or removing it brings them back. Your own posts are never capped.

feed_limits
: (optional) the same number for single feeds, by the address written in the
  feed list, for example a busy feed held lower, or 0 for one to show whole.
  An address no collection lists is ignored.

  max_items_per_feed: 1000
  feed_limits:
    https://feed.koreatimes.co.kr/k/allnews.xml: 200

harvest
: (optional) settings for the harvest verb. pause is the wait between two
  requests to one host, a duration such as 500ms or 2s (default 500ms; 0s turns
  it off). A value that is not a duration, or is negative, is a configuration
  error (exit 78). failing_days (default 7) and failing_attempts (default 3)
  say when harvest warns that a feed keeps failing: every attempt in that many
  days failed, and there were at least that many. log_days (default 90) is how
  long the record of attempts is kept. Each is a whole number of 1 or more, else
  a configuration error (exit 78).

  harvest:
    pause: 1s
    failing_days: 7
    failing_attempts: 3
    log_days: 90

collections
: (required) list of collection objects

Each collection object:
  file
  : (required) path to the collection Markdown document

  title
  : (optional, default: filename) display name

  generator
  : (optional) per-collection page generator YAML override

  mode
  : (optional) rendering mode: "aggregate" (default) or "page-index"
     "aggregate"  feed-item cards from the items table (default), written to
                  STEM_items.html
     "page-index" simple <ul> link list from the pages table, written to
                  STEM.html

  html
  : (optional) true or false: whether antenna writes HTML for the collection,
     its page and its posts. Default: true. false makes the collection
     Markdown-only: generate writes STEM_items.md (always, whatever
     markdownItems says), the RSS and the feed-list OPML and no HTML, and
     removes a STEM_items.html left by an earlier run. Post HTML from before is left
     (generate says how many files remain). A post made later is stored with
     its .md address as its link, and the sitemap lists it that way. A link to
     such a post or to the collection's own files stays a .md link. The
     collection's generator is not used (validate warns). html: false with
     markdownItems: false, or with mode: page-index, is a configuration error
     (exit 78). Readers that are not Markdown aware show a Markdown-only site as
     plain text, so use it for BonBon and cmarkbrowser.

  markdownItems
  : (optional) true or false: whether generate writes STEM_items.md, the
     Markdown rendering of the collection's items. Default: true for every
     collection except pages.md, whose items are the site's own pages. false
     turns it off (the HTML, RSS and OPML are unchanged and a stale file is
     removed); true turns it on for pages.md.

Example antenna.yaml:

  htdocs: htdocs
  port: 8000
  base_url: https://example.org
  subsites:
    - url: https://example.org/opml
      title: opml
    - url: https://example.org/antenna
  bonbon:
    urlSearch: https://example.org/search
  collections:
    - file: index.md                 # aggregate (default)
    - file: links.md
      generator: links-page.yaml
    - file: pages.md
      mode: page-index               # renders a simple link list

# PAGE.YAML (page generator)

lang
: (optional, default: en-US) lang= attribute on <html>

title
: (optional) page <title> override

meta
: (optional) list of <meta> element attribute maps

link
: (optional) list of <link> element attribute maps

script
: (optional) list of <script> element attribute maps

style
: (optional) inline CSS injected at end of <head>

header
: (optional) innerHTML of <header>

nav
: (optional) innerHTML of <nav aria-label="Site navigation">

top_content
: (optional) content between <nav> and <main>

bottom_content
: (optional) content between </main> and <footer>

footer
: (optional) innerHTML of <footer>

allowed_meta_fields
: (optional) allowlist of front matter keys to emit as <meta>

Example page.yaml:

  lang: en-US
  link:
    - rel: stylesheet
      type: text/css
      href: /css/site.css
  header: |
    <h1>My Blog</h1>
  nav: |
    <ul>
      <li><a href="/">Home</a></li>
      <li><a href="/about.html">About</a></li>
    </ul>
  footer: |
    <p>&copy; 2026 Your Name</p>
  allowed_meta_fields:
    - title
    - author
    - description
    - keywords

# SEE ALSO

antenna help metadata
antenna help accessibility


