# SearXNG

A privacy-respecting metasearch engine: it sends your query to more than 200
search services (web, images, news, maps, code, science) and merges the results,
without storing searches or profiling users. It also serves a JSON API, which
makes it a good web-search backend for AI chat apps.

## What gets created

- One application (`searxng`, image `searxng/searxng:2026.12.20-7338ddb46`) on
  port 8080
- One config, `settings`, mounted at `/etc/searxng/settings.yml`. It layers a
  few changes on SearXNG's defaults: the JSON output format and the image proxy
  are on, and the bot limiter is off.
- One volume, `cache` → `/var/cache/searxng`

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | Optional, e.g. `https://search.example.com`. |
| **Instance name** | Shown in the page title and header. |
| **Contact URL** | Optional, e.g. `mailto:admin@example.com`. Wikidata and OpenStreetMap require one, so their results only appear when it is set. |
| **Secret key** | Leave blank to auto-generate. |

## After install

Attach a domain and search. To use it as the web-search tool in **Open WebUI**
or **LibreChat** from this marketplace, point them at
`http://<app>:8080/search?q=<query>&format=json`.

## Notes

- The bot limiter is off, since it needs Valkey. If you expose the instance
  publicly, put the route behind authentication: an open instance can get your
  server rate-limited by the search engines it queries.
- To enable or disable engines, edit `settings.yml` in the `settings` config in
  Miabi and redeploy. See the
  [settings reference](https://docs.searxng.org/admin/settings/index.html).
- SearXNG publishes rolling, date-stamped releases. Each template version pins
  the image it was published with.

## Data and backups

Nothing important is stored: the `cache` volume can be dropped at any time.
