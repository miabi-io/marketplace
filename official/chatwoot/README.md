# Chatwoot

A customer support inbox: website live chat, e-mail, WhatsApp, Telegram,
Facebook, Instagram, SMS and API channels in one place, with canned responses,
automation rules, a help center, CSAT surveys and reports.

## What gets created

- `web` (image `chatwoot/chatwoot:v4.21.0`) on port 3000, serving the dashboard,
  the chat widget and the API. It loads the database schema on first start and
  migrates on upgrades.
- `sidekiq`, the same image running background jobs. It starts once the web app
  is healthy.
- `postgres` (image `pgvector/pgvector:pg17`) with the `postgres` volume.
  Chatwoot's migrations need the `vector` extension, which the managed
  PostgreSQL image doesn't ship, so the database runs as an application.
- A dedicated Redis 8 instance (`redis`) for jobs and real-time updates
- One volume, `storage`, shared by `web` and `sidekiq` for attachments
- A route for the **Public URL** when its domain belongs to this workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | The address Chatwoot is served on, e.g. `https://support.example.com`. The chat widget script is served from it. |
| **Secret key base, database password** | Leave blank to auto-generate. |
| **Allow sign-ups** | Off by default: only people you invite can join. |
| **SMTP host, port, username, password, sender** | Optional, but without them agents get no invitation or notification e-mails. |

## After install

Open the Public URL: the onboarding page creates the first super admin and
account. Add an inbox under **Settings → Inboxes**; for a website, paste the
widget snippet it gives you into your site. The first start takes a few
minutes while the schema loads.

## Data and backups

Conversations and settings live in the `postgres` volume, attachments in the
`storage` volume. Because the database runs as an application, Miabi's managed
database backups don't cover it: back up the `postgres` volume, or run
`pg_dump` from the `postgres` application's terminal.
