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

package api

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"

	"github.com/jkaninda/okapi"
	marketplace "github.com/miabi-io/marketplace"
	"github.com/miabi-io/marketplace/internal/buildinfo"
	"github.com/miabi-io/marketplace/internal/catalog"
	"github.com/miabi-io/marketplace/internal/usage"
	"github.com/miabi-io/marketplace/manifest"
)

// Handlers serves the API over a loaded catalog.
type Handlers struct {
	cat   *catalog.Catalog
	usage *usage.Service
}

// Register serves the API; a nil usage turns the telemetry endpoint off.
func Register(app *okapi.Okapi, cat *catalog.Catalog, u *usage.Service) {
	h := &Handlers{cat: cat, usage: u}
	registerUsage(app, h)

	app.Get("/v1/catalog", okapi.H(h.Catalog),
		okapi.DocSummary("List every template"),
		okapi.Description("Every template with its listing fields, install counts and all versions (digest, release info, manifest URL), without manifest bodies. The sync call for clients: fetch only the manifests whose digest you don't hold. Bare JSON (no envelope); ETag-conditional, returns 304 when If-None-Match matches."),
		okapi.Tag("catalog"),
		okapi.DocResponseHeader("ETag", "string", "Catalog digest; echo back as If-None-Match for a conditional GET."),
		okapi.DocResponse(http.StatusOK, &catalog.Document{}),
		okapi.DocResponse(http.StatusNotModified, nil),
	).WithInput(&CatalogRequest{})

	app.Get("/v1/export", h.Export,
		okapi.DocSummary("Export the full catalog bundle (deprecated)"),
		okapi.Description("Deprecated: use GET /v1/catalog and fetch manifests per version. The full bundle (every version's manifest, inline). Kept for Miabi releases that sync from it. Bare JSON; ETag-conditional."),
		okapi.Tag("catalog"),
		okapi.Deprecated(),
		okapi.DocResponseHeader("ETag", "string", "Catalog digest; echo back as If-None-Match for a conditional GET."),
		okapi.DocResponseHeader("Deprecation", "string", "RFC 9745 deprecation date."),
		okapi.DocResponseHeader("Link", "string", "The successor endpoint, rel=\"successor-version\"."),
		okapi.DocResponse(http.StatusOK, &catalog.Bundle{}),
		okapi.DocResponse(http.StatusNotModified, nil),
	)

	app.Get("/v1/index", h.Index,
		okapi.DocSummary("Lightweight machine index"),
		okapi.Description("The lightweight machine index (sources, versions, digests). Bare JSON; ETag-conditional."),
		okapi.Tag("catalog"),
		okapi.DocResponseHeader("ETag", "string", "Catalog digest."),
		okapi.DocResponse(http.StatusOK, &catalog.Index{}),
		okapi.DocResponse(http.StatusNotModified, nil),
	)

	app.Get("/v1/templates", okapi.H(h.ListTemplates),
		okapi.DocSummary("Search & list templates"),
		okapi.Description("Paginated search/filter over the catalog. Offset pagination: page (1-based) + per_page (default 24, max 100)."),
		okapi.Tag("templates"),
		okapi.DocResponse(http.StatusOK, &Envelope[catalog.Page]{}),
	).WithInput(&ListTemplatesRequest{})

	app.Get("/v1/templates/{name}", okapi.H(h.GetTemplate),
		okapi.DocSummary("Template detail"),
		okapi.Description("A template's detail: listing, all versions, README, and the manifest of the requested version (?version, default latest)."),
		okapi.Tag("templates"),
		okapi.DocResponse(http.StatusOK, &Envelope[Detail]{}),
		okapi.DocResponse(http.StatusNotFound, &ErrorResponse{}),
	).WithInput(&TemplateRequest{})

	app.Get("/v1/templates/{name}/versions/{version}", okapi.H(h.GetVersion),
		okapi.DocSummary("Version metadata"),
		okapi.Description("One version's metadata + digest."),
		okapi.Tag("templates"),
		okapi.DocResponse(http.StatusOK, &Envelope[VersionDetail]{}),
		okapi.DocResponse(http.StatusNotFound, &ErrorResponse{}),
	).WithInput(&VersionRequest{})

	app.Get("/v1/templates/{name}/versions/{version}/manifest", okapi.H(h.GetManifest),
		okapi.DocSummary("Raw template manifest"),
		okapi.Description("The raw template.yaml to install; the version digest is the ETag. Content-Type application/yaml; ETag-conditional."),
		okapi.Tag("templates"),
		okapi.DocResponseHeader("ETag", "string", "Version digest."),
		okapi.DocResponse(http.StatusOK, ""),
		okapi.DocResponse(http.StatusNotModified, nil),
		okapi.DocResponse(http.StatusNotFound, &ErrorResponse{}),
	).WithInput(&VersionRequest{})

	app.Get("/v1/categories", h.Categories,
		okapi.DocSummary("Category facets"),
		okapi.Description("The category facets (name + count)."),
		okapi.Tag("catalog"),
		okapi.DocResponse(http.StatusOK, &Envelope[[]catalog.CategoryFacet]{}),
	)

	app.Get("/v1/version", h.Version,
		okapi.DocSummary("Build version"),
		okapi.Description("The running build: catalog version (the release tag, without its leading v), commit and build date."),
		okapi.Tag("ops"),
		okapi.DocResponse(http.StatusOK, &Envelope[BuildInfo]{}),
	)

	// Served at exactly the path the schema's $id names, so an editor's YAML language server resolves it.
	app.Get("/schema/template.schema.json", h.Schema,
		okapi.DocSummary("Template manifest JSON Schema"),
		okapi.Description("The JSON Schema describing a miabi.io/v1 Template, for editor validation. Served at its own $id URL; ETag-conditional."),
		okapi.Tag("catalog"),
		okapi.DocResponseHeader("ETag", "string", "Schema digest."),
		okapi.DocResponse(http.StatusOK, ""),
		okapi.DocResponse(http.StatusNotModified, nil),
	)

	app.Get("/healthz", h.Health,
		okapi.DocSummary("Liveness probe"),
		okapi.Tag("ops"),
		okapi.DocResponse(http.StatusOK, &HealthResponse{}),
	)

	app.Get("/metrics", h.Metrics,
		okapi.DocSummary("Prometheus metrics"),
		okapi.Description("Prometheus text exposition of catalog gauges."),
		okapi.Tag("ops"),
		okapi.DocResponse(http.StatusOK, ""),
	)
}

// CatalogRequest narrows the catalog listing.
type CatalogRequest struct {
	Source string `query:"source" enum:"official,community" description:"Only templates from this source."`
}

// Catalog returns bare JSON like Export so sync clients decode it directly; one ETag covers every filter.
func (h *Handlers) Catalog(c *okapi.Context, in *CatalogRequest) error {
	if h.notModified(c, h.cat.DocumentETag()) {
		return c.String(http.StatusNotModified, "")
	}
	return c.JSON(http.StatusOK, h.cat.Document(in.Source))
}

// exportDeprecatedAt is 2026-12-21 as RFC 9745's @epoch form.
const exportDeprecatedAt = "@1797811200"

var exportRequests atomic.Int64

// Export returns the full bundle as bare JSON (no envelope) so the consumer decodes it directly.
func (h *Handlers) Export(c *okapi.Context) error {
	exportRequests.Add(1)
	c.SetHeader("Deprecation", exportDeprecatedAt)
	c.SetHeader("Link", `</v1/catalog>; rel="successor-version"`)
	if h.notModified(c, h.cat.ETag()) {
		return c.String(http.StatusNotModified, "")
	}
	return c.JSON(http.StatusOK, h.cat.Bundle())
}

// Index returns the lightweight machine index (sources, versions, digests).
func (h *Handlers) Index(c *okapi.Context) error {
	if h.notModified(c, h.cat.ETag()) {
		return c.String(http.StatusNotModified, "")
	}
	return c.JSON(http.StatusOK, h.cat.Index())
}

type ListTemplatesRequest struct {
	Q                 string `query:"q" description:"Free-text search over name, tags, category and description. Every word must match; misspelt words match near names and tags."`
	Source            string `query:"source" enum:"official,community" description:"Filter by source."`
	Category          string `query:"category" description:"Filter by category name or slug."`
	Tag               string `query:"tag" description:"Filter by tag."`
	Sort              string `query:"sort" enum:"name,updated,popularity" description:"Sort order (default: best match for q, then featured); popularity ranks by active installs, then all-time installs."`
	IncludeDeprecated bool   `query:"include_deprecated" description:"Also list deprecated templates (hidden by default)."`
	Page              int    `query:"page" default:"1" description:"1-based page number."`
	PerPage           int    `query:"per_page" default:"24" description:"Items per page (max 100; larger values are clamped)."`
}

// ListTemplates is the paginated search/filter endpoint (storefront + clients).
func (h *Handlers) ListTemplates(c *okapi.Context, in *ListTemplatesRequest) error {
	page := h.cat.Search(catalog.Query{
		Q:                 in.Q,
		Source:            in.Source,
		Category:          in.Category,
		Tag:               in.Tag,
		Sort:              in.Sort,
		IncludeDeprecated: in.IncludeDeprecated,
		Page:              in.Page,
		PerPage:           in.PerPage,
	})
	return ok(c, page)
}

// TemplateRequest identifies a template (name) and an optional version.
type TemplateRequest struct {
	Name    string `path:"name" required:"true" description:"Template name."`
	Version string `query:"version" description:"Specific version (default: latest)."`
}

func (h *Handlers) GetTemplate(c *okapi.Context, in *TemplateRequest) error {
	t, found := h.cat.Get(in.Name)
	if !found {
		return fail(c, http.StatusNotFound, "TEMPLATE_NOT_FOUND", "template not found")
	}
	ver, vok := t.Installable(), true
	if in.Version != "" {
		ver, vok = t.FindVersion(in.Version)
	}
	if !vok {
		return fail(c, http.StatusNotFound, "VERSION_NOT_FOUND", "template version not found")
	}
	return ok(c, DetailOf(h.cat, t, ver))
}

// VersionRequest identifies a specific template version by name + version path.
type VersionRequest struct {
	Name    string `path:"name" required:"true" description:"Template name."`
	Version string `path:"version" required:"true" description:"Version identifier."`
}

// GetVersion returns one version's metadata + digest.
func (h *Handlers) GetVersion(c *okapi.Context, in *VersionRequest) error {
	t, found := h.cat.Get(in.Name)
	if !found {
		return fail(c, http.StatusNotFound, "TEMPLATE_NOT_FOUND", "template not found")
	}
	ver, vok := t.FindVersion(in.Version)
	if !vok {
		return fail(c, http.StatusNotFound, "VERSION_NOT_FOUND", "template version not found")
	}
	return ok(c, VersionDetail{Name: t.Name, Slug: t.Name, Source: t.Source, Version: ver.Version, Digest: ver.Digest, Metadata: ver.Manifest.Metadata, Release: ver.Release})
}

// GetManifest returns the raw template.yaml to install; the digest is the ETag.
func (h *Handlers) GetManifest(c *okapi.Context, in *VersionRequest) error {
	t, found := h.cat.Get(in.Name)
	if !found {
		return fail(c, http.StatusNotFound, "TEMPLATE_NOT_FOUND", "template not found")
	}
	ver, vok := t.FindVersion(in.Version)
	if !vok {
		return fail(c, http.StatusNotFound, "VERSION_NOT_FOUND", "template version not found")
	}
	if h.notModified(c, `"`+ver.Digest+`"`) {
		return c.String(http.StatusNotModified, "")
	}
	// Data, not String: String writes text/plain, which would override the documented Content-Type.
	return c.Data(http.StatusOK, "application/yaml; charset=utf-8", ver.Raw)
}

// Categories returns the category facets.
func (h *Handlers) Categories(c *okapi.Context) error {
	return ok(c, h.cat.Categories())
}

// HealthResponse is the liveness probe body.
type HealthResponse struct {
	Status string `json:"status"`
}

// The embedded schema is fixed for the life of the binary, so its ETag is computed once.
var schemaETag = func() string {
	sum := sha256.Sum256(marketplace.TemplateSchema)
	return `"` + hex.EncodeToString(sum[:]) + `"`
}()

// Schema uses application/json, not application/schema+json, because editors and consumers agree on the former.
func (h *Handlers) Schema(c *okapi.Context) error {
	if h.notModified(c, schemaETag) {
		return c.String(http.StatusNotModified, "")
	}
	// Data, not String: String writes text/plain and would override the Content-Type.
	return c.Data(http.StatusOK, "application/json; charset=utf-8", marketplace.TemplateSchema)
}

// Health ignores the usage database on purpose: losing it must not take the storefront out of rotation.
func (h *Handlers) Health(c *okapi.Context) error {
	return c.JSON(http.StatusOK, HealthResponse{Status: "ok"})
}

// BuildInfo identifies the running build. Version is "dev" outside a release.
type BuildInfo struct {
	Version   string `json:"version"`
	CommitID  string `json:"commit_id"`
	BuildDate string `json:"build_date"`
}

// Version reports the running build.
func (h *Handlers) Version(c *okapi.Context) error {
	return ok(c, BuildInfo{Version: buildinfo.Version, CommitID: buildinfo.CommitID, BuildDate: buildinfo.BuildDate})
}

// Metrics exposes a small Prometheus text exposition (dependency-free).
func (h *Handlers) Metrics(c *okapi.Context) error {
	counts := map[string]int{}
	versions := 0
	for _, t := range h.cat.Templates() {
		counts[t.Source]++
		versions += len(t.Versions)
	}
	var b strings.Builder
	b.WriteString("# HELP marketplace_build_info Version and commit of the running build.\n")
	b.WriteString("# TYPE marketplace_build_info gauge\n")
	fmt.Fprintf(&b, "marketplace_build_info{version=%q,commit=%q} 1\n", buildinfo.Version, buildinfo.CommitID)
	b.WriteString("# HELP marketplace_templates_total Number of templates by source.\n")
	b.WriteString("# TYPE marketplace_templates_total gauge\n")
	for _, s := range []string{catalog.SourceOfficial, catalog.SourceCommunity} {
		fmt.Fprintf(&b, "marketplace_templates_total{source=%q} %d\n", s, counts[s])
	}
	b.WriteString("# HELP marketplace_versions_total Number of published template versions.\n")
	b.WriteString("# TYPE marketplace_versions_total gauge\n")
	fmt.Fprintf(&b, "marketplace_versions_total %d\n", versions)
	b.WriteString("# HELP marketplace_export_requests_total Requests to the deprecated /v1/export, to judge when it can be removed.\n")
	b.WriteString("# TYPE marketplace_export_requests_total counter\n")
	fmt.Fprintf(&b, "marketplace_export_requests_total %d\n", exportRequests.Load())
	if h.usage != nil {
		h.usage.WriteMetrics(&b)
	}
	c.SetHeader("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	return c.String(http.StatusOK, b.String())
}

func (h *Handlers) notModified(c *okapi.Context, etag string) bool {
	c.SetHeader("ETag", etag)
	c.SetHeader("Cache-Control", "public, max-age=300")
	return c.Header("If-None-Match") == etag
}

// Detail is the template detail document.
type Detail struct {
	Entry    catalog.Listing    `json:"entry"`
	Source   string             `json:"source"`
	Featured bool               `json:"featured,omitempty"`
	Meta     catalog.Metadata   `json:"meta"`
	Readme   string             `json:"readme,omitempty"`
	Versions []VersionRef       `json:"versions"`
	Manifest *manifest.Manifest `json:"manifest"`
	Related  []catalog.Listing  `json:"related"`
}

// VersionRef is one entry of a template's version history.
type VersionRef struct {
	Version string           `json:"version"`
	Digest  string           `json:"digest"`
	Release *catalog.Release `json:"release,omitempty"`
	Images  []VersionImage   `json:"images"`
}

// VersionImage is one application's image in a version, for the changelog's image diff.
type VersionImage struct {
	App   string `json:"app"`
	Image string `json:"image"`
	Tag   string `json:"tag"`
}

// VersionDetail is one version's metadata + digest.
type VersionDetail struct {
	Name     string            `json:"name"`
	Slug     string            `json:"slug"` // deprecated: alias of Name, for pre-rename consumers
	Source   string            `json:"source"`
	Version  string            `json:"version"`
	Digest   string            `json:"digest"`
	Metadata manifest.Metadata `json:"metadata"`
	Release  *catalog.Release  `json:"release,omitempty"`
}

const relatedLimit = 6

func DetailOf(cat *catalog.Catalog, t *catalog.Template, ver catalog.Version) Detail {
	refs := make([]VersionRef, 0, len(t.Versions))
	for _, v := range t.Versions {
		imgs := make([]VersionImage, 0, len(v.Manifest.Applications))
		for _, a := range catalog.ImageSpecs(v.Manifest) {
			imgs = append(imgs, VersionImage{App: a.Name, Image: a.Image, Tag: a.Tag})
		}
		refs = append(refs, VersionRef{Version: v.Version, Digest: v.Digest, Release: v.Release, Images: imgs})
	}
	return Detail{
		Entry:    cat.Listing(t),
		Source:   t.Source,
		Featured: t.Meta.Featured,
		Meta:     t.Meta,
		Readme:   t.Readme,
		Versions: refs,
		Manifest: ver.Manifest,
		Related:  cat.Related(t, relatedLimit),
	}
}
