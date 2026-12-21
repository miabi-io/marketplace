# Directus

A headless CMS and data platform: it wraps a SQL database in an instant REST and
GraphQL API and gives editors a no-code admin app with roles, permissions, flows
(automations), file management and dashboards.

## What gets created

- One application (`directus`, image `directus/directus:12.7.0`) on port 8055.
  It installs or migrates the database and ensures the admin account on every
  start.
- A PostgreSQL 17 database (`db`) holding your content and Directus' system tables
- Two volumes: `uploads` → `/directus/uploads` for files, and `extensions` →
  `/directus/extensions` for custom extensions
- A route for the **Public URL** when its domain belongs to this workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | The address Directus is served on, e.g. `https://cms.example.com`. |
| **Admin e-mail / password** | The first administrator. Leave the password blank to auto-generate it. |
| **Secret** | Signs access tokens. Leave blank to auto-generate. |

## After install

Open the Public URL and sign in with the admin e-mail and password. Create your
collections in **Settings → Data Model**; their API is available right away at
`/items/<collection>` and `/graphql`.

Mail, SSO, caching with Redis and S3 storage are environment variables: add them
to the application's environment in Miabi (see the Directus configuration docs).

## License

Directus is under the Business Source License: free for organisations under
US$5 million in annual revenue. Larger organisations need a commercial license.

## Data and backups

Content and settings are in the database; uploaded files are in the `uploads`
volume. Back up both.
