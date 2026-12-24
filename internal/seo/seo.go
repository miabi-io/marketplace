/*
 * Copyright 2026 Jonas Kaninda
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 */

// Package seo serves the storefront pages with their own head tags and body content, so crawlers need no JavaScript.
package seo

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/jkaninda/logger"
	"github.com/jkaninda/okapi"
	"github.com/miabi-io/marketplace/internal/api"
	"github.com/miabi-io/marketplace/internal/catalog"
	"github.com/miabi-io/marketplace/internal/web"
)

const DefaultBaseURL = "https://marketplace.miabi.io"

const (
	markerStart = "<!-- seo:start -->"
	markerEnd   = "<!-- seo:end -->"
	appRoot     = `<div id="app"></div>`
)

// The SPA sets the same titles client-side (web/src/utils/titles.ts).
const (
	siteName     = "Miabi Marketplace"
	homeTitle    = "Self-hosted app templates for Docker — " + siteName
	homeDesc     = "Official and community templates to self-host apps, databases and full stacks on your own server. One-click install with Miabi, the open-source PaaS for Docker."
	homeHeading  = "Deploy anything on Miabi"
	homeIntro    = "Official and community templates — apps, databases and full stacks, installed in one click with managed dependencies wired for you."
	aboutTitle   = "About — " + siteName
	aboutDesc    = "What the Miabi Marketplace is, how official and community templates are reviewed and validated, and how to point Miabi at it."
	missingTitle = "Page not found — " + siteName
	ogImagePath  = "/og-image.png"
	// descMax keeps a meta description inside what a result snippet shows.
	descMax = 160
	// perPage must match PER_PAGE in web/src/stores/catalog.ts, or the seeded list misses.
	perPage = 24
)

// Server renders the shell with per-page head tags and content.
type Server struct {
	cat  *catalog.Catalog
	base string

	// The shell around the head block and the app root's content.
	prefix, middle, suffix string
	shell                  bool
	// Without both markers and the app root the shell is served untouched: a second <title> past </html> is worse than the default.
	markers bool

	readmes map[string]template.HTML
}

func New(cat *catalog.Catalog, baseURL string) *Server {
	s := &Server{cat: cat, base: strings.TrimSuffix(baseURL, "/"), readmes: map[string]template.HTML{}}
	if s.base == "" {
		s.base = DefaultBaseURL
	}
	if cat != nil {
		for _, t := range cat.Templates() {
			s.readmes[t.Name] = renderMarkdown(t.Readme)
		}
	}
	if raw, err := fs.ReadFile(web.Assets, "dist/index.html"); err == nil {
		s.loadShell(string(raw))
	}
	return s
}

func (s *Server) loadShell(doc string) {
	s.shell = true
	start := strings.Index(doc, markerStart)
	end := strings.Index(doc, markerEnd)
	root := strings.Index(doc, appRoot)
	if start < 0 || end < start || root < end {
		logger.Warn("storefront shell has no seo markers or app root: serving its default head on every page",
			"start", markerStart, "end", markerEnd, "root", appRoot)
		s.prefix, s.middle, s.suffix, s.markers = doc, "", "", false
		return
	}
	open := root + len(appRoot) - len("</div>")
	s.prefix, s.middle, s.suffix, s.markers = doc[:start], doc[end+len(markerEnd):open], doc[open:], true
}

// Register serves the storefront; its NoRoute handler answers every path no route claims.
func Register(app *okapi.Okapi, cat *catalog.Catalog, baseURL string) {
	New(cat, baseURL).routes(app)
}

func (s *Server) routes(app *okapi.Okapi) {
	app.Use(noIndexAPI)
	app.Get("/robots.txt", s.Robots, okapi.DocSummary("robots.txt"), okapi.Tag("seo"))
	app.Get("/sitemap.xml", s.Sitemap, okapi.DocSummary("XML sitemap of the catalog"), okapi.Tag("seo"))
	app.Get("/", s.Home, okapi.DocSummary("Storefront home"), okapi.Tag("seo"))
	app.Get("/about", s.About, okapi.DocSummary("About page"), okapi.Tag("seo"))
	app.Get("/templates", s.redirectHome, okapi.DocSummary("Template list (redirects home)"), okapi.Tag("seo"))
	app.Get("/templates/{name}", s.Template, okapi.DocSummary("Template page"), okapi.Tag("seo"))
	app.Get("/categories", s.redirectHome, okapi.DocSummary("Category list (redirects home)"), okapi.Tag("seo"))
	app.Get("/categories/{slug}", s.Category, okapi.DocSummary("Category page"), okapi.Tag("seo"))
	app.NoRoute(s.Fallback)
}

// noIndexAPI keeps JSON out of the index with a header: a robots.txt block would stop crawlers rendering the pages that fetch it.
func noIndexAPI(c *okapi.Context) error {
	if strings.HasPrefix(c.Request().URL.Path, "/v1/") {
		c.SetHeader("X-Robots-Tag", "noindex")
	}
	return c.Next()
}

func (s *Server) Robots(c *okapi.Context) error {
	body := "User-agent: *\nAllow: /\n\n" +
		"# Bulk machine endpoints. The rest of /v1/ stays open: the storefront renders from it.\n" +
		"Disallow: /v1/catalog\nDisallow: /v1/export\nDisallow: /v1/index\n" +
		"Disallow: /openapi.json\nDisallow: /schema/\n\n" +
		"Sitemap: " + s.base + "/sitemap.xml\n"
	c.SetHeader("Cache-Control", "public, max-age=3600")
	return c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(body))
}

type urlEntry struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

type urlSet struct {
	XMLName xml.Name   `xml:"urlset"`
	NS      string     `xml:"xmlns,attr"`
	URLs    []urlEntry `xml:"url"`
}

func (s *Server) Sitemap(c *okapi.Context) error {
	var newest string
	byCategory := map[string]string{}
	var pages []urlEntry
	templates := s.cat.Templates()
	for i := range templates {
		if templates[i].Meta.Deprecated {
			continue
		}
		l := templates[i].Listing()
		newest = max(newest, l.Updated)
		if l.Category != "" {
			slug := catalog.CategorySlug(l.Category)
			byCategory[slug] = max(byCategory[slug], l.Updated)
		}
		pages = append(pages, urlEntry{Loc: s.templateURL(l.Name), LastMod: l.Updated})
	}
	set := urlSet{NS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	set.URLs = append(set.URLs, urlEntry{Loc: s.base + "/", LastMod: newest}, urlEntry{Loc: s.base + "/about"})
	for _, f := range s.cat.Categories() {
		if updated, ok := byCategory[f.Slug]; ok {
			set.URLs = append(set.URLs, urlEntry{Loc: s.categoryURL(f.Slug), LastMod: updated})
		}
	}
	set.URLs = append(set.URLs, pages...)
	body, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		return err
	}
	c.SetHeader("Cache-Control", "public, max-age=3600")
	return c.Data(http.StatusOK, "application/xml; charset=utf-8", []byte(xml.Header+string(body)+"\n"))
}

// Home serves the catalog list for the filters in the URL.
func (s *Server) Home(c *okapi.Context) error {
	q := c.Request().URL.Query()
	if category := q.Get("category"); category != "" {
		if f, ok := s.facet(category); ok {
			q.Del("category")
			target := "/categories/" + f.Slug
			if rest := q.Encode(); rest != "" {
				target += "?" + rest
			}
			c.Redirect(http.StatusMovedPermanently, target)
			return nil
		}
	}
	list, params := s.search(q, "")
	p := pageMeta{
		Title:       homeTitle,
		Description: homeDesc,
		Canonical:   s.base + "/",
		OGType:      "website",
	}
	// Only plain pagination is its own page; filtered views all point at the catalog.
	if len(q) == 1 && list.Page > 1 && list.Page <= list.TotalPages && q.Get("page") == strconv.Itoa(list.Page) {
		p.Title = fmt.Sprintf("Self-hosted app templates for Docker, page %d — %s", list.Page, siteName)
		p.Canonical = fmt.Sprintf("%s/?page=%d", s.base, list.Page)
	}
	p.JSONLD = s.collection(siteName, homeDesc, p.Canonical, list)
	p.Body = s.listPage(homeHeading, homeIntro, "/", q, list)
	p.Seed = s.listSeed(params, list)
	return s.render(c, p)
}

// Category serves one category's landing page.
func (s *Server) Category(c *okapi.Context) error {
	slug := c.Param("slug")
	f, ok := s.facet(slug)
	if !ok {
		return s.notFound(c)
	}
	if slug != f.Slug {
		c.Redirect(http.StatusMovedPermanently, "/categories/"+f.Slug)
		return nil
	}
	q := c.Request().URL.Query()
	list, params := s.search(q, f.Slug)
	all := s.cat.Search(catalog.Query{Category: f.Slug, PerPage: 100})
	canonical := s.categoryURL(f.Slug)
	desc := categoryDesc(f.Category, all.Items)
	p := pageMeta{
		Title:       fmt.Sprintf("Self-hosted %s apps — %s", f.Category, siteName),
		Description: desc,
		Canonical:   canonical,
		OGType:      "website",
		JSONLD:      []any{s.collection("Self-hosted "+f.Category+" apps", desc, canonical, all), s.breadcrumb(f.Category, nil)},
		Body: s.listPage("Self-hosted "+f.Category+" apps",
			"Official and community "+f.Category+" templates, installed in one click with managed dependencies wired for you.",
			"/categories/"+f.Slug, q, list),
		Seed: s.listSeed(params, list),
	}
	return s.render(c, p)
}

func (s *Server) facet(category string) (catalog.CategoryFacet, bool) {
	slug := catalog.CategorySlug(category)
	for _, f := range s.cat.Categories() {
		if f.Slug == slug {
			return f, true
		}
	}
	return catalog.CategoryFacet{}, false
}

// search runs the storefront's own list query and returns the parameters it would send.
func (s *Server) search(q url.Values, category string) (catalog.Page, url.Values) {
	page, err := strconv.Atoi(q.Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	params := url.Values{"page": {strconv.Itoa(page)}, "per_page": {strconv.Itoa(perPage)}}
	for _, k := range []string{"q", "source", "tag", "sort"} {
		if v := q.Get(k); v != "" {
			params.Set(k, v)
		}
	}
	if category != "" {
		params.Set("category", category)
	}
	return s.cat.Search(catalog.Query{
		Q: q.Get("q"), Source: q.Get("source"), Tag: q.Get("tag"), Sort: q.Get("sort"),
		Category: category, Page: page, PerPage: perPage,
	}), params
}

func (s *Server) listSeed(params url.Values, list catalog.Page) map[string]any {
	return map[string]any{
		"/v1/templates?" + params.Encode(): list,
		"/v1/categories":                   s.cat.Categories(),
	}
}

func (s *Server) listPage(heading, intro, path string, q url.Values, list catalog.Page) string {
	link := func(page int) string {
		next := url.Values{}
		for k, v := range q {
			next[k] = v
		}
		next.Del("page")
		if page > 1 {
			next.Set("page", strconv.Itoa(page))
		}
		if len(next) == 0 {
			return path
		}
		return path + "?" + next.Encode()
	}
	data := listBody{Heading: heading, Intro: intro, Categories: s.cat.Categories(), Page: list}
	if list.Page > 1 {
		data.Prev = link(min(list.Page-1, list.TotalPages))
	}
	if list.Page < list.TotalPages {
		data.Next = link(list.Page + 1)
	}
	return execBody("list", data)
}

func (s *Server) collection(name, desc, url string, list catalog.Page) map[string]any {
	items := make([]any, 0, len(list.Items))
	for i, l := range list.Items {
		items = append(items, map[string]any{
			"@type": "ListItem", "position": (list.Page-1)*list.PerPage + i + 1, "name": l.DisplayName, "url": s.templateURL(l.Name),
		})
	}
	return map[string]any{
		"@context":    "https://schema.org",
		"@type":       "CollectionPage",
		"name":        name,
		"description": desc,
		"url":         url,
		"isPartOf":    s.website(),
		"mainEntity":  map[string]any{"@type": "ItemList", "numberOfItems": list.Total, "itemListElement": items},
	}
}

func (s *Server) website() map[string]any {
	return map[string]any{"@type": "WebSite", "name": siteName, "url": s.base + "/"}
}

func (s *Server) About(c *okapi.Context) error {
	return s.render(c, s.aboutPage())
}

func (s *Server) aboutPage() pageMeta {
	url := s.base + "/about"
	var categories []catalog.CategoryFacet
	if s.cat != nil {
		categories = s.cat.Categories()
	}
	return pageMeta{
		Title:       aboutTitle,
		Description: aboutDesc,
		Canonical:   url,
		OGType:      "website",
		JSONLD: map[string]any{
			"@context":    "https://schema.org",
			"@type":       "AboutPage",
			"name":        aboutTitle,
			"description": aboutDesc,
			"url":         url,
			"isPartOf":    s.website(),
		},
		Body: execBody("about", listBody{Categories: categories}),
	}
}

// redirectHome covers the parent paths the SPA has no route for; a redirect avoids a soft 404.
func (s *Server) redirectHome(c *okapi.Context) error {
	c.Redirect(http.StatusMovedPermanently, s.base+"/")
	return nil
}

func (s *Server) Template(c *okapi.Context) error {
	t, found := s.cat.Get(c.Param("name"))
	if !found {
		return s.renderMissing(c, "Template not found", "It may have been renamed or removed from the catalog.")
	}
	return s.render(c, s.templatePage(t))
}

func (s *Server) templatePage(t *catalog.Template) pageMeta {
	detail := api.DetailOf(s.cat, t, t.Installable())
	l := detail.Entry
	url := s.templateURL(t.Name)
	desc := templateDesc(l)

	app := map[string]any{
		"@context":            "https://schema.org",
		"@type":               "SoftwareApplication",
		"name":                l.DisplayName,
		"description":         desc,
		"url":                 url,
		"applicationCategory": "DeveloperApplication",
		"operatingSystem":     "Linux, Docker",
		"softwareVersion":     l.Version,
		"offers": map[string]any{
			"@type": "Offer", "price": "0", "priceCurrency": "USD",
		},
	}
	if l.Icon != "" {
		app["image"] = l.Icon
	}
	if l.Homepage != "" {
		app["sameAs"] = l.Homepage
	}
	if l.Updated != "" {
		app["dateModified"] = l.Updated
	}
	if l.Author != nil && l.Author.Name != "" {
		app["author"] = map[string]any{"@type": "Person", "name": l.Author.Name}
	}

	return pageMeta{
		Title:       fmt.Sprintf("Self-host %s with Docker — %s", l.DisplayName, siteName),
		Description: desc,
		Canonical:   url,
		OGType:      "website",
		JSONLD:      []any{app, s.breadcrumb(l.Category, &l)},
		Body: execBody("template", templateBody{
			Entry: l, Category: l.Category, CategorySlug: catalog.CategorySlug(l.Category),
			Detail: detail, Readme: s.readmes[t.Name],
		}),
		Seed: map[string]any{"/v1/templates/" + t.Name: detail},
	}
}

// breadcrumb gives the result a Home › Category › Name trail.
func (s *Server) breadcrumb(category string, leaf *catalog.Listing) map[string]any {
	var items []any
	add := func(label, url string) {
		items = append(items, map[string]any{"@type": "ListItem", "position": len(items) + 1, "name": label, "item": url})
	}
	add(siteName, s.base+"/")
	if category != "" {
		add(category, s.categoryURL(catalog.CategorySlug(category)))
	}
	if leaf != nil {
		add(leaf.DisplayName, s.templateURL(leaf.Name))
	}
	return map[string]any{
		"@context":        "https://schema.org",
		"@type":           "BreadcrumbList",
		"itemListElement": items,
	}
}

// Fallback serves the built files and answers everything else with a real 404, which okapi's SPA fallback would send as 200.
func (s *Server) Fallback(c *okapi.Context) error {
	r := c.Request()
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return c.String(http.StatusNotFound, "not found")
	}
	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name != "index.html" && !strings.HasPrefix(path.Base(name), ".") {
		if info, err := fs.Stat(web.Assets, "dist/"+name); err == nil && !info.IsDir() {
			// Vite hashes only the names under assets/.
			maxAge := "86400"
			if strings.HasPrefix(name, "assets/") {
				maxAge = "31536000, immutable"
			}
			c.SetHeader("Cache-Control", "public, max-age="+maxAge)
			http.ServeFileFS(c.ResponseWriter(), r, web.Assets, "dist/"+name)
			return nil
		}
	}
	if strings.HasPrefix(name, "v1/") {
		return c.String(http.StatusNotFound, "not found")
	}
	return s.notFound(c)
}

func (s *Server) notFound(c *okapi.Context) error {
	return s.renderMissing(c, "Page not found", "That URL is not part of the marketplace.")
}

func (s *Server) renderMissing(c *okapi.Context, heading, intro string) error {
	title := missingTitle
	if heading != "Page not found" {
		title = heading + " — " + siteName
	}
	return s.renderStatus(c, http.StatusNotFound, pageMeta{
		Title:       title,
		Description: homeDesc,
		OGType:      "website",
		NoIndex:     true,
		Body:        execBody("notfound", listBody{Heading: heading, Intro: intro, Categories: s.cat.Categories()}),
	})
}

// pageMeta is everything a page is rendered from.
type pageMeta struct {
	Title       string
	Description string
	Canonical   string
	OGType      string
	NoIndex     bool
	JSONLD      any
	// Body is trusted HTML placed inside the app root, which Vue empties on mount.
	Body string
	// Seed maps an API path to the data the SPA would fetch from it.
	Seed map[string]any
}

func (s *Server) render(c *okapi.Context, p pageMeta) error {
	return s.renderStatus(c, http.StatusOK, p)
}

func (s *Server) renderStatus(c *okapi.Context, status int, p pageMeta) error {
	if !s.shell {
		return c.String(http.StatusNotFound, "not found")
	}
	c.SetHeader("Cache-Control", "no-cache")
	return c.Data(status, "text/html; charset=utf-8", []byte(s.document(p)))
}

func (s *Server) document(p pageMeta) string {
	if !s.markers {
		return s.prefix
	}
	return s.prefix + s.head(p) + s.middle + p.Body + "</div>" + seedScript(p.Seed) + strings.TrimPrefix(s.suffix, "</div>")
}

func (s *Server) head(p pageMeta) string {
	img := s.base + ogImagePath
	var b strings.Builder
	tag := func(format string, args ...any) {
		b.WriteString("    ")
		fmt.Fprintf(&b, format, args...)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	tag("<title>%s</title>", html.EscapeString(p.Title))
	tag(`<meta name="description" content="%s" />`, html.EscapeString(p.Description))
	if p.NoIndex {
		tag(`<meta name="robots" content="noindex,follow" />`)
	} else {
		tag(`<meta name="robots" content="index,follow" />`)
	}
	if p.Canonical != "" {
		tag(`<link rel="canonical" href="%s" />`, html.EscapeString(p.Canonical))
	}

	tag(`<meta property="og:type" content="%s" />`, html.EscapeString(p.OGType))
	tag(`<meta property="og:site_name" content="%s" />`, siteName)
	tag(`<meta property="og:locale" content="en_US" />`)
	if p.Canonical != "" {
		tag(`<meta property="og:url" content="%s" />`, html.EscapeString(p.Canonical))
	}
	tag(`<meta property="og:title" content="%s" />`, html.EscapeString(p.Title))
	tag(`<meta property="og:description" content="%s" />`, html.EscapeString(p.Description))
	tag(`<meta property="og:image" content="%s" />`, html.EscapeString(img))

	tag(`<meta name="twitter:card" content="summary_large_image" />`)
	tag(`<meta name="twitter:title" content="%s" />`, html.EscapeString(p.Title))
	tag(`<meta name="twitter:description" content="%s" />`, html.EscapeString(p.Description))
	tag(`<meta name="twitter:image" content="%s" />`, html.EscapeString(img))

	if p.JSONLD != nil {
		if data, err := json.Marshal(p.JSONLD); err == nil {
			tag(`<script type="application/ld+json">%s</script>`, data)
		}
	}
	b.WriteString("    ")
	return b.String()
}

func (s *Server) templateURL(name string) string { return s.base + "/templates/" + name }

func (s *Server) categoryURL(slug string) string { return s.base + "/categories/" + slug }

// templateDesc pads a short manifest description, which on its own gives search engines too little to show.
func templateDesc(l catalog.Listing) string {
	desc := strings.TrimSpace(l.Description)
	if desc == "" {
		return fmt.Sprintf("Deploy %s on Miabi, the open-source PaaS for Docker.", l.DisplayName)
	}
	if !strings.HasSuffix(desc, ".") {
		desc += "."
	}
	for _, pitch := range []string{
		fmt.Sprintf(" Self-host %s on your own server in one click with Miabi, the open-source PaaS for Docker.", l.DisplayName),
		" Self-host it in one click with Miabi, the PaaS for Docker.",
		" One-click install with Miabi.",
	} {
		if len(desc)+len(pitch) <= descMax {
			return desc + pitch
		}
	}
	return clamp(desc, descMax)
}

func categoryDesc(category string, items []catalog.Listing) string {
	const pitch = " One-click Docker templates for Miabi."
	names := make([]string, 0, len(items))
	for _, l := range items {
		names = append(names, l.DisplayName)
	}
	desc := fmt.Sprintf("Self-host %s apps on your own server", category)
	for n := len(names); n > 0; n-- {
		full := desc + ": " + strings.Join(names[:n], ", ")
		if n < len(names) {
			full += " and more"
		}
		if full += "." + pitch; len(full) <= descMax {
			return full
		}
	}
	return desc + "." + pitch
}

// clamp trims a description to n characters on a word boundary.
func clamp(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := s[:n]
	if i := strings.LastIndex(cut, " "); i > n/2 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,.;:—-") + "…"
}
