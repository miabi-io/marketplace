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

package catalog

import (
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/miabi-io/marketplace/manifest"
)

// Bundle is the GET /v1/export document; keep the JSON tags in sync with Miabi's remote.Bundle.
type Bundle struct {
	ETag        string           `json:"etag"`
	GeneratedAt string           `json:"generatedAt"`
	Templates   []BundleTemplate `json:"templates"`
}

type BundleTemplate struct {
	Name string `json:"name"`
	// Deprecated: alias of Name for consumers that still read "slug"; remove once all Miabi instances read "name".
	Slug     string          `json:"slug"`
	Source   string          `json:"source"`
	Versions []BundleVersion `json:"versions"`
	// Deprecation fields are additive: a consumer that predates them simply keeps listing the template.
	Deprecated      bool   `json:"deprecated,omitempty"`
	DeprecationNote string `json:"deprecation_note,omitempty"`
	ReplacedBy      string `json:"replaced_by,omitempty"`
}

type BundleVersion struct {
	Version  string   `json:"version"`
	Digest   string   `json:"digest"`
	Manifest string   `json:"manifest"` // raw template.yaml
	Release  *Release `json:"release,omitempty"`
}

// Bundle builds the full export document.
func (c *Catalog) Bundle() Bundle {
	b := Bundle{ETag: c.etag, GeneratedAt: c.generatedAt, Templates: make([]BundleTemplate, 0, len(c.templates))}
	for _, t := range c.templates {
		bt := BundleTemplate{Name: t.Name, Slug: t.Name, Source: t.Source,
			Deprecated: t.Meta.Deprecated, DeprecationNote: t.Meta.DeprecationNote, ReplacedBy: t.Meta.ReplacedBy}
		for _, v := range t.Versions {
			bt.Versions = append(bt.Versions, BundleVersion{Version: v.Version, Digest: v.Digest, Manifest: string(v.Raw), Release: v.Release})
		}
		b.Templates = append(b.Templates, bt)
	}
	return b
}

// Document is the GET /v1/catalog document: every template and version without manifest bodies, which are fetched per digest.
type Document struct {
	ETag      string             `json:"etag"`
	Templates []DocumentTemplate `json:"templates"`
}

type DocumentTemplate struct {
	Listing
	Installable string            `json:"installable"`
	Releases    []DocumentVersion `json:"releases"`
}

type DocumentVersion struct {
	Version     string   `json:"version"`
	Digest      string   `json:"digest"`
	ManifestURL string   `json:"manifest_url"`
	Release     *Release `json:"release,omitempty"`
}

// Document builds the catalog listing; an empty source lists both.
func (c *Catalog) Document(source string) Document {
	d := Document{ETag: c.DocumentETag(), Templates: make([]DocumentTemplate, 0, len(c.templates))}
	for i := range c.templates {
		t := &c.templates[i]
		if source != "" && t.Source != source {
			continue
		}
		dt := DocumentTemplate{Listing: c.Listing(t), Installable: t.Installable().Version,
			Releases: make([]DocumentVersion, 0, len(t.Versions))}
		dt.Freshness = nil // the ETag does not cover the weekly freshness report, so a 304 would serve it stale
		for _, v := range t.Versions {
			dt.Releases = append(dt.Releases, DocumentVersion{Version: v.Version, Digest: v.Digest,
				ManifestURL: "/v1/templates/" + t.Name + "/versions/" + v.Version + "/manifest", Release: v.Release})
		}
		d.Templates = append(d.Templates, dt)
	}
	return d
}

// Index is the GET /v1/index document: versions and digests without manifests, for cheap freshness checks.
type Index struct {
	ETag        string          `json:"etag"`
	GeneratedAt string          `json:"generatedAt"`
	Templates   []IndexTemplate `json:"templates"`
}

type IndexTemplate struct {
	Name        string         `json:"name"`
	Slug        string         `json:"slug"` // deprecated: alias of Name, for pre-rename consumers
	Source      string         `json:"source"`
	DisplayName string         `json:"display_name"`
	Category    string         `json:"category,omitempty"`
	Deprecated  bool           `json:"deprecated,omitempty"`
	Versions    []IndexVersion `json:"versions"`
}

type IndexVersion struct {
	Version    string `json:"version"`
	Digest     string `json:"digest"`
	Released   string `json:"released,omitempty"`
	Breaking   bool   `json:"breaking,omitempty"`
	Deprecated bool   `json:"deprecated,omitempty"`
}

// Index builds the lightweight machine index.
func (c *Catalog) Index() Index {
	idx := Index{ETag: c.etag, GeneratedAt: c.generatedAt, Templates: make([]IndexTemplate, 0, len(c.templates))}
	for _, t := range c.templates {
		it := IndexTemplate{Name: t.Name, Slug: t.Name, Source: t.Source, DisplayName: t.Latest().Manifest.Metadata.DisplayName,
			Category: t.Latest().Manifest.Metadata.Category, Deprecated: t.Meta.Deprecated}
		for _, v := range t.Versions {
			r := v.Info()
			it.Versions = append(it.Versions, IndexVersion{Version: v.Version, Digest: v.Digest, Released: r.Released, Breaking: r.Breaking, Deprecated: r.Deprecated})
		}
		idx.Templates = append(idx.Templates, it)
	}
	return idx
}

// Listing is the storefront card view of a template (its latest version).
type Listing struct {
	Name            string             `json:"name"`
	Slug            string             `json:"slug"` // deprecated: alias of Name, for pre-rename consumers
	DisplayName     string             `json:"display_name"`
	Description     string             `json:"description"`
	Category        string             `json:"category"`
	Icon            string             `json:"icon,omitempty"`
	Tags            []string           `json:"tags,omitempty"`
	Homepage        string             `json:"homepage,omitempty"`
	Author          *manifest.Author   `json:"author,omitempty"`
	Source          string             `json:"source"`
	Featured        bool               `json:"featured,omitempty"`
	Verified        bool               `json:"verified,omitempty"`
	Installs        int64              `json:"installs,omitempty"`
	Active          int64              `json:"active,omitempty"`
	Version         string             `json:"version"`
	Versions        []string           `json:"versions"`
	Applications    int                `json:"applications"`
	Databases       int                `json:"databases"`
	Volumes         int                `json:"volumes"`
	Configs         int                `json:"configs"`
	Jobs            int                `json:"jobs"`
	DBOnly          bool               `json:"db_only"`
	Updated         string             `json:"updated,omitempty"`
	Deprecated      bool               `json:"deprecated,omitempty"`
	DeprecationNote string             `json:"deprecation_note,omitempty"`
	ReplacedBy      string             `json:"replaced_by,omitempty"`
	Freshness       *TemplateFreshness `json:"freshness,omitempty"`
}

// Listing builds the card view of a template.
func (t *Template) Listing() Listing {
	m := t.Installable().Manifest
	vers := make([]string, 0, len(t.Versions))
	for _, v := range t.Versions {
		vers = append(vers, v.Version)
	}
	return Listing{
		Name: t.Name, Slug: t.Name, DisplayName: m.Metadata.DisplayName, Description: m.Metadata.Description,
		Category: m.Metadata.Category, Icon: m.Metadata.Icon, Tags: m.Metadata.Tags,
		Homepage: m.Metadata.Homepage, Author: m.Metadata.Author, Source: t.Source,
		Featured: t.Meta.Featured, Verified: t.Meta.Verified, Version: m.Metadata.Version, Versions: vers,
		Applications: len(m.Applications), Databases: len(m.Databases), Volumes: len(m.Volumes),
		Configs: len(m.Configs), Jobs: len(m.Jobs),
		DBOnly:  m.IsDatabaseOnly(),
		Updated: t.Latest().Info().Released, Deprecated: t.Meta.Deprecated,
		DeprecationNote: t.Meta.DeprecationNote, ReplacedBy: t.Meta.ReplacedBy,
		Freshness: t.Freshness,
	}
}

// CategoryFacet is one entry of GET /v1/categories.
type CategoryFacet struct {
	Category string `json:"category"`
	Slug     string `json:"slug"`
	Count    int    `json:"count"`
}

// Categories returns the category facets (by latest version), sorted by name.
func (c *Catalog) Categories() []CategoryFacet {
	counts := map[string]int{}
	for _, t := range c.templates {
		cat := t.Latest().Manifest.Metadata.Category
		if cat == "" {
			cat = "Uncategorized"
		}
		counts[cat]++
	}
	out := make([]CategoryFacet, 0, len(counts))
	for cat, n := range counts {
		out = append(out, CategoryFacet{Category: cat, Slug: CategorySlug(cat), Count: n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Category < out[j].Category })
	return out
}

var slugSep = regexp.MustCompile(`[^a-z0-9]+`)

// CategorySlug is the category's URL segment on the storefront.
func CategorySlug(category string) string {
	return strings.Trim(slugSep.ReplaceAllString(strings.ToLower(category), "-"), "-")
}

// Related ranks the other templates by shared category and tags, best match first.
func (c *Catalog) Related(t *Template, limit int) []Listing {
	self := t.Listing()
	type match struct {
		listing Listing
		score   int
	}
	var matches []match
	for i := range c.templates {
		o := &c.templates[i]
		if o.Name == t.Name || o.Meta.Deprecated {
			continue
		}
		l := c.Listing(o)
		score := 0
		if l.Category != "" && l.Category == self.Category {
			score += 2
		}
		for _, tag := range l.Tags {
			if slices.Contains(self.Tags, tag) {
				score++
			}
		}
		if score > 0 {
			matches = append(matches, match{l, score})
		}
	}
	sort.SliceStable(matches, func(i, j int) bool { return matches[i].score > matches[j].score })
	out := make([]Listing, 0, limit)
	for _, m := range matches[:min(limit, len(matches))] {
		out = append(out, m.listing)
	}
	return out
}

// Query parameterizes a paginated search over the catalog.
type Query struct {
	Q        string
	Source   string
	Category string
	Tag      string
	Sort     string // empty = best match, then featured; name | updated | popularity (active installs, then all-time installs)
	// IncludeDeprecated lists retired templates too; the storefront hides them by default.
	IncludeDeprecated bool
	Page              int
	PerPage           int
}

// Page is one page of search results.
type Page struct {
	Items      []Listing `json:"items"`
	Page       int       `json:"page"`
	PerPage    int       `json:"per_page"`
	Total      int       `json:"total"`
	TotalPages int       `json:"total_pages"`
}

// Search filters, sorts, and paginates the catalog (offset pagination).
func (c *Catalog) Search(q Query) Page {
	if q.PerPage <= 0 {
		q.PerPage = 24
	}
	if q.PerPage > 100 {
		q.PerPage = 100
	}
	if q.Page <= 0 {
		q.Page = 1
	}
	searching := strings.TrimSpace(q.Q) != ""
	query := c.parseQuery(q.Q)
	scores := map[string]int{}

	var matched []Listing
	for i := range c.templates {
		t := &c.templates[i]
		if q.Source != "" && t.Source != q.Source {
			continue
		}
		if t.Meta.Deprecated && !q.IncludeDeprecated {
			continue
		}
		l := c.Listing(t)
		if q.Category != "" && !strings.EqualFold(l.Category, q.Category) && CategorySlug(l.Category) != q.Category {
			continue
		}
		if q.Tag != "" && !containsFold(l.Tags, q.Tag) {
			continue
		}
		if searching {
			score := query.score(&c.search[i])
			if score == 0 {
				continue
			}
			scores[l.Name] = score
		}
		matched = append(matched, l)
	}

	// By default the best match comes first, then featured, within the (already name-ordered) set.
	switch q.Sort {
	case "name":
	case "updated":
		sort.SliceStable(matched, func(i, j int) bool { return matched[i].Updated > matched[j].Updated })
	case "popularity":
		sort.SliceStable(matched, func(i, j int) bool {
			a, b := matched[i], matched[j]
			if a.Active != b.Active {
				return a.Active > b.Active
			}
			return a.Installs > b.Installs
		})
	default:
		sort.SliceStable(matched, func(i, j int) bool {
			a, b := matched[i], matched[j]
			if scores[a.Name] != scores[b.Name] {
				return scores[a.Name] > scores[b.Name]
			}
			return a.Featured && !b.Featured
		})
	}

	total := len(matched)
	totalPages := (total + q.PerPage - 1) / q.PerPage
	if totalPages == 0 {
		totalPages = 1
	}
	start := (q.Page - 1) * q.PerPage
	if start > total {
		start = total
	}
	end := start + q.PerPage
	if end > total {
		end = total
	}
	return Page{
		Items:      append([]Listing{}, matched[start:end]...),
		Page:       q.Page,
		PerPage:    q.PerPage,
		Total:      total,
		TotalPages: totalPages,
	}
}

func containsFold(haystack []string, needle string) bool {
	for _, h := range haystack {
		if strings.Contains(strings.ToLower(h), strings.ToLower(needle)) {
			return true
		}
	}
	return false
}
