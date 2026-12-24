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

package seo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/jkaninda/okapi"
	"github.com/miabi-io/marketplace/internal/api"
	"github.com/miabi-io/marketplace/internal/catalog"
)

var ldRe = regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`)

func TestBaseURLDefaults(t *testing.T) {
	if got := New(nil, "").base; got != DefaultBaseURL {
		t.Errorf("empty base: got %q, want %q", got, DefaultBaseURL)
	}
	if got := New(nil, "https://example.test/").base; got != "https://example.test" {
		t.Errorf("trailing slash should be trimmed, got %q", got)
	}
}

func TestBuiltShellCarriesTheMarkers(t *testing.T) {
	s := New(nil, "")
	if !s.shell {
		t.Skip("SPA not built into the binary (make build-ui)")
	}
	if !s.markers {
		t.Fatal("markers missing from the built index.html: the head block would never be replaced")
	}
	if strings.Contains(s.prefix, "<title>") || strings.Contains(s.middle, "<title>") {
		t.Error("the default <title> is outside the markers, so a page would render two titles")
	}
	if !strings.Contains(s.middle, "</head>") {
		t.Error("expected the shell's </head> after the marked block")
	}
}

func TestHeadRendersPageTags(t *testing.T) {
	s := New(nil, "https://example.test")
	head := s.head(pageMeta{
		Title:       "GitLab — Miabi Marketplace",
		Description: `A "complete" DevOps platform`,
		Canonical:   "https://example.test/templates/gitlab",
		OGType:      "website",
		JSONLD:      map[string]any{"@context": "https://schema.org", "@type": "SoftwareApplication", "name": "GitLab"},
	})

	for _, want := range []string{
		"<title>GitLab — Miabi Marketplace</title>",
		`<link rel="canonical" href="https://example.test/templates/gitlab" />`,
		`<meta property="og:url" content="https://example.test/templates/gitlab" />`,
		`<meta property="og:image" content="https://example.test/og-image.png" />`,
		`<meta name="robots" content="index,follow" />`,
	} {
		if !strings.Contains(head, want) {
			t.Errorf("head is missing %s\n%s", want, head)
		}
	}
	// A quote in a description must not break out of the attribute.
	if strings.Contains(head, `content="A "complete"`) {
		t.Error("description was not attribute-escaped")
	}
	m := ldRe.FindStringSubmatch(head)
	if m == nil {
		t.Fatal("no JSON-LD block")
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(m[1]), &doc); err != nil {
		t.Fatalf("JSON-LD is not valid JSON: %v", err)
	}
	if doc["name"] != "GitLab" {
		t.Errorf("JSON-LD name = %v", doc["name"])
	}
}

// The served title has to match the one About.vue sets client-side.
func TestAboutPageHead(t *testing.T) {
	s := New(nil, "https://example.test")
	head := s.head(s.aboutPage())
	for _, want := range []string{
		"<title>About — Miabi Marketplace</title>",
		`<link rel="canonical" href="https://example.test/about" />`,
		`"@type":"AboutPage"`,
	} {
		if !strings.Contains(head, want) {
			t.Errorf("about head is missing %s\n%s", want, head)
		}
	}
}

func TestHeadNoIndex(t *testing.T) {
	head := New(nil, "https://example.test").head(pageMeta{NoIndex: true})
	if !strings.Contains(head, `content="noindex,follow"`) {
		t.Errorf("expected noindex, got %s", head)
	}
}

func TestClamp(t *testing.T) {
	if got := clamp("short", 160); got != "short" {
		t.Errorf("short description should pass through, got %q", got)
	}
	long := strings.Repeat("word ", 60)
	got := clamp(long, descMax)
	if len(got) > descMax+len("…") {
		t.Errorf("clamp exceeded the limit: %d chars", len(got))
	}
	if !strings.HasSuffix(got, "…") {
		t.Errorf("a clamped description should end in an ellipsis, got %q", got)
	}
}

const testShell = `<html><head><!-- seo:start --><title>x</title><!-- seo:end --></head><body><div id="app"></div><script src="/a.js"></script></body></html>`

func testSite(t *testing.T) (*okapi.Okapi, *Server) {
	t.Helper()
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	s := New(cat, "https://example.test")
	s.loadShell(testShell)
	app := okapi.New()
	api.Register(app, cat, nil)
	s.routes(app)
	return app, s
}

func get(app *okapi.Okapi, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestTemplatePagesCarryTheirContent(t *testing.T) {
	app, s := testSite(t)
	templates := s.cat.Templates()
	titles := map[string]string{}
	for i := range templates {
		name := templates[i].Name
		rec := get(app, "/templates/"+name)
		body := rec.Body.String()
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d", name, rec.Code)
		}
		if n := strings.Count(body, "<h1"); n != 1 {
			t.Errorf("%s: %d h1 elements, want 1", name, n)
		}
		if templates[i].Readme != "" && !strings.Contains(body, "<h2>Readme</h2>") {
			t.Errorf("%s: README is not in the served HTML", name)
		}
		if !strings.HasSuffix(body, `</script><script src="/a.js"></script></body></html>`) {
			t.Errorf("%s: the shell after the app root was not kept", name)
		}
		p := s.templatePage(&templates[i])
		if other, dup := titles[p.Title]; dup {
			t.Errorf("%s and %s share the title %q", name, other, p.Title)
		}
		titles[p.Title] = name
		if len(p.Description) > descMax+len("…") || len(p.Description) < 60 {
			t.Errorf("%s: description is %d chars: %q", name, len(p.Description), p.Description)
		}
	}
}

var seedRe = regexp.MustCompile(`(?s)<script type="application/json" id="seed">(.*?)</script>`)

// A seed that differs from the API would make the page change content once the SPA mounts.
func TestSeedMatchesTheAPI(t *testing.T) {
	app, _ := testSite(t)
	for _, page := range []string{"/", "/?page=2", "/?q=git&sort=name", "/categories/ai", "/templates/gitlab"} {
		m := seedRe.FindStringSubmatch(get(app, page).Body.String())
		if m == nil {
			t.Fatalf("%s: no seed", page)
		}
		var seed map[string]json.RawMessage
		if err := json.Unmarshal([]byte(m[1]), &seed); err != nil {
			t.Fatal(err)
		}
		for path, got := range seed {
			var want struct {
				Data json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal(get(app, path).Body.Bytes(), &want); err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			if string(got) != string(want.Data) {
				t.Errorf("%s: seed for %s differs from the API", page, path)
			}
		}
	}
}

func TestStatusesAndRedirects(t *testing.T) {
	app, _ := testSite(t)
	for _, tc := range []struct {
		path     string
		status   int
		location string
	}{
		{"/", http.StatusOK, ""},
		{"/categories/ai", http.StatusOK, ""},
		{"/categories/AI", http.StatusMovedPermanently, "/categories/ai"},
		{"/?category=AI", http.StatusMovedPermanently, "/categories/ai"},
		{"/?category=AI&sort=name", http.StatusMovedPermanently, "/categories/ai?sort=name"},
		{"/categories", http.StatusMovedPermanently, "https://example.test/"},
		{"/categories/nope", http.StatusNotFound, ""},
		{"/templates/nope", http.StatusNotFound, ""},
		{"/nope", http.StatusNotFound, ""},
		{"/assets/gone.js", http.StatusNotFound, ""},
		{"/index.html", http.StatusNotFound, ""},
	} {
		rec := get(app, tc.path)
		if rec.Code != tc.status || rec.Header().Get("Location") != tc.location {
			t.Errorf("%s: got %d %q, want %d %q", tc.path, rec.Code, rec.Header().Get("Location"), tc.status, tc.location)
		}
		if tc.status == http.StatusNotFound {
			body := rec.Body.String()
			if !strings.Contains(body, `content="noindex,follow"`) || strings.Contains(body, `rel="canonical"`) {
				t.Errorf("%s: a 404 page must be noindex without a canonical", tc.path)
			}
		}
	}
}

func TestCanonicals(t *testing.T) {
	app, _ := testSite(t)
	for path, want := range map[string]string{
		"/":                        "https://example.test/",
		"/?page=2":                 "https://example.test/?page=2",
		"/?page=999":               "https://example.test/",
		"/?q=git":                  "https://example.test/",
		"/categories/ai?sort=name": "https://example.test/categories/ai",
	} {
		if body := get(app, path).Body.String(); !strings.Contains(body, `<link rel="canonical" href="`+want+`" />`) {
			t.Errorf("%s: canonical is not %s", path, want)
		}
	}
}

func TestCrawlersMayFetchWhatThePagesNeed(t *testing.T) {
	app, _ := testSite(t)
	robots := get(app, "/robots.txt").Body.String()
	if strings.Contains(robots, "Disallow: /v1/\n") || strings.Contains(robots, "Disallow: /v1/templates") {
		t.Errorf("robots.txt blocks the storefront's own API:\n%s", robots)
	}
	if got := get(app, "/v1/templates").Header().Get("X-Robots-Tag"); got != "noindex" {
		t.Errorf("X-Robots-Tag on /v1/ = %q", got)
	}
	if got := get(app, "/templates/gitlab").Header().Get("X-Robots-Tag"); got != "" {
		t.Errorf("X-Robots-Tag on a page = %q", got)
	}
}

func TestSitemap(t *testing.T) {
	app, _ := testSite(t)
	body := get(app, "/sitemap.xml").Body.String()
	for _, want := range []string{
		"<loc>https://example.test/categories/ai</loc>",
		"<loc>https://example.test/templates/gitlab</loc>",
		"<lastmod>20",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("sitemap is missing %s", want)
		}
	}
}

func TestReadmeMarkdownIsSanitized(t *testing.T) {
	got := string(renderMarkdown("# Title\n\n<script>alert(1)</script>\n\n[x](javascript:alert(1))"))
	if strings.Contains(got, "<script") || strings.Contains(got, "javascript:") {
		t.Errorf("unsafe HTML survived: %s", got)
	}
	if !strings.Contains(got, "<h2>Title</h2>") {
		t.Errorf("heading was not demoted: %s", got)
	}
}
