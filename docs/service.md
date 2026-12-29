# Marketplace service

Reference for running and developing the service behind
[marketplace.miabi.io](https://marketplace.miabi.io). To add or update a template, see
[CONTRIBUTING.md](../CONTRIBUTING.md).

## Configuration

| Variable | Purpose |
|----------|---------|
| `MARKETPLACE_PORT` | Port to listen on (default `8088`). |
| `MARKETPLACE_BASE_URL` | Public origin for canonical URLs and the sitemap (default `https://marketplace.miabi.io`). Set it when hosting a fork. |
| `MARKETPLACE_DATABASE_URL` | PostgreSQL URL; turns on [install counts](#install-counts). |
| `MARKETPLACE_TRUSTED_PROXIES` | Comma-separated CIDRs trusted for `X-Forwarded-For` (default: private ranges). |

## API

The service mirrors the Miabi/Posta stack (Go + Okapi, `{success,data,error}`
envelope on client routes). Machine routes (`/v1/catalog`, `/v1/index`,
`/v1/export`) return their raw document so a consumer can decode it directly.

`/v1/catalog` lists every template and version with digests and release info,
but not the manifests. A client fetches only the manifests whose digest it
doesn't hold, from each version's `manifest_url`. `/v1/export` (every manifest
inline) is deprecated: it answers with `Deprecation` and `Link:
</v1/catalog>; rel="successor-version"` headers and stays for Miabi releases
that sync from it. `/metrics` counts its requests
(`marketplace_export_requests_total`) to show when it can go.

The full reference — every route, parameters, and schemas — is served live and
interactive:

| Path | Purpose |
|------|---------|
| `/docs` | **Interactive API documentation** (browse and try every endpoint). |
| `/openapi.json` | The raw OpenAPI spec behind `/docs`. |
| `/healthz` · `/metrics` | Health probe + Prometheus metrics. |
| `/v1/version` | Running build: catalog version (the release tag, without its `v`), commit and build date. |
| `/robots.txt` · `/sitemap.xml` | Crawler surface; the sitemap is generated from the catalog. |

## Storefront

A Vue 3 + Pinia SPA (`web/`) served by the same binary, at `/`,
`/categories/{slug}`, `/templates/{name}` and `/about`. Search is instant — results
follow typing, with no submit button — and every filter is mirrored into the URL, so
any result set is a shareable link.

Search runs in memory over the embedded catalog (`internal/catalog/search.go`). Every
word must match the name, tags, category, `keywords` (`metadata.yaml`) or description, and results are ranked in that
order. A word found in no template is treated as a typo and matched against similar
names, tags and categories.

### SEO

`internal/seo` serves each page complete, so a crawler needs no JavaScript:

- **Head:** the block between `<!-- seo:start -->` and `<!-- seo:end -->` in
  `web/index.html` is replaced with the page's title, description, canonical URL, Open
  Graph tags and JSON-LD. The SPA sets the same titles from `web/src/utils/titles.ts`;
  change both together.
- **Content:** `<div id="app">` is filled with the page's text, README and links
  (`internal/seo/templates/body.html`). Vue replaces it on mount. A JSON seed next to it
  answers the SPA's first API calls, so the page does not fall back to a loading state.
- **Crawling:** `/sitemap.xml` lists every template and category with its last update.
  `/robots.txt` blocks only the bulk endpoints; the rest of `/v1/` must stay fetchable
  because the pages render from it, and `X-Robots-Tag: noindex` keeps it out of results.
- **Status codes:** unknown URLs answer 404, and old `/?category=` links redirect to the
  category page.

A template's manifest `description` and `README.md` are its search listing, so write
them for someone who has not heard of the app.

Canonical URLs and the sitemap need an absolute origin, and a request's `Host`
header is not trustworthy, so it comes from `MARKETPLACE_BASE_URL` (default
`https://marketplace.miabi.io`). Set it when hosting a fork.

`make build-ui` builds it with Vite and stages the output into
`internal/web/dist`, where `go build` embeds it; `make dev-ui` runs the Vite dev
server on :3100 with `/v1` proxied to a local `make run`. Only a `.gitkeep` is
committed under `internal/web/dist`, so a clean checkout still builds — the API
serves, and the storefront 404s until the UI is built.

## How Miabi consumes it

Miabi does a conditional GET (ETag) of `/v1/catalog` every 15 minutes, fetches
only the manifests it does not already hold, and falls back to `/v1/export` on a
server without the catalog route. A static `export.json` URL is fetched as-is.
It caches the result in Redis and merges it with its embedded
official floor and per-workspace custom imports, serving Official / Community /
Custom tabs locally (search + pagination are done client-side, so no server
round-trips are needed).

Miabi syncs from the hosted registry by default. A platform admin can point it
at a fork or an internal mirror under **Admin → Marketplace → Settings**
(Enterprise), or pin it with `MIABI_MARKETPLACE_URL`. A server base URL and a
static `export.json` URL are both accepted. `MIABI_MARKETPLACE_ENABLED=false`
turns the sync off (embedded-only, air-gapped).

## Install counts

Miabi servers that send [anonymous telemetry](https://docs.miabi.io/docs/operations/telemetry)
report once a day, to `POST /v1/telemetry/templates`, how many installs of each
public template exist (`active`) and how many were ever made (`installs`). The
service keeps the reports in PostgreSQL and every 15 minutes publishes the sums into
listings, `/v1/catalog` and the `popularity` sort. Templates stay in git; the database
holds usage only.

Set `MARKETPLACE_DATABASE_URL` (`postgres://user:password@host:5432/marketplace`) to turn
it on; the tables are created on first connection. Without it the endpoint answers 503 and
listings carry no counts, which is fine for a mirror or fork.

The storefront does not depend on the database. If it is down, at startup or later, pages
and the API keep working with the last known counts, reports get a 503, and the service
retries every 30 seconds. `/healthz` stays green; alert on `marketplace_usage_database_up`.

What gets published:

- a template appears once **3 installations** report it, each seen on at least
  **2 different days**, so a scripted burst of fake reports adds nothing at first;
- one installation adds at most **50 active** and **200 installs** per template;
- **active** counts only installations that reported in the last 7 days;
- installations silent for 24 months are deleted.

Each client address may send 30 reports an hour. The limiter is in memory only:
addresses are never stored. It reads the client from `X-Forwarded-For` only when
the request comes through a trusted proxy: private ranges by default, or the
comma-separated CIDRs in `MARKETPLACE_TRUSTED_PROXIES`. `/metrics` counts accepted,
rejected and rate-limited reports, and installations not counted yet.

Several replicas can share one database. The report limit is per replica. A daily job
prunes old installations, and a `daily` table keeps each template's published counts per
day. Back the database up like any other; lost counts rebuild in about two days as servers
report again, but the daily history does not.
