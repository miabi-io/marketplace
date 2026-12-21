# Typesense

A fast, typo-tolerant search engine: instant search-as-you-type, faceting and
filtering, geo search, synonyms, curation, and vector and semantic search. An
open-source alternative to Algolia and a lighter alternative to Elasticsearch.

## What gets created

- One application (`typesense`, image `typesense/typesense:30.2`) on port 8108
- One volume, `data` → `/data`, holding the on-disk copy of every collection

## Inputs

| Input | Notes |
|---|---|
| **Admin API key** | Full access to everything. Leave blank to auto-generate. Keep it on your servers. |

## After install

Apps in the same workspace reach Typesense at `http://<app>:8108` with the
`X-TYPESENSE-API-KEY` header. To search from browsers, attach a domain and
create a search-only key with the admin key:

```sh
curl -X POST <url>/keys -H "X-TYPESENSE-API-KEY: <admin key>" \
  -d '{"description":"search","actions":["documents:search"],"collections":["*"]}'
```

Use only that key in front-end code, never the admin key.

## Resources

Typesense keeps every indexed field in memory: plan for about two to three times
the size of your indexed data in RAM, and set the app's memory limit to match.

## Data and backups

Collections are in the `data` volume. Back it up, or take a consistent snapshot
with the `/operations/snapshot` API first.
