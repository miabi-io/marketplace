# Plausible Analytics

Lightweight, cookie-free web analytics: page views, sources, goals, funnels and
custom events on a single-page dashboard, with no personal data collected and no
cookie banner needed. This is Plausible Community Edition, the self-hosted build
of plausible.io.

## What gets created

- One application (`plausible`, image `ghcr.io/plausible/community-edition:v3.2.2`)
  on port 8000. It creates and migrates its databases on every start.
- One application (`clickhouse`, image `clickhouse/clickhouse-server:24.12-alpine`),
  internal only, which stores every recorded event. It is tuned for small
  servers and keeps its own query logs for 30 days.
- A PostgreSQL 17 database (`db`) for accounts, sites and settings
- Two volumes: `data` → `/var/lib/plausible` and `events` → `/var/lib/clickhouse`
- A route for the **Public URL** when its domain belongs to this workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | The address Plausible is served on, e.g. `https://plausible.example.com`. |
| **Secret key base** | Leave blank to auto-generate. Changing it later signs everyone out. |
| **Registration** | `invite_only` (default) lets only invited people join after the first account; `true` closes sign-up entirely; `false` leaves it open. |
| **Sender address, SMTP host, port, username, password, Implicit TLS** | Leave the host blank to run without mail. Password resets, invitations and e-mail reports need a working sender. |

## After install

Open the Public URL and register: the first account becomes the owner. Add a
site, then paste the tracking snippet Plausible shows into your site's `<head>`.

## Resources

ClickHouse is the heavy part: give the node at least 2 GB of free memory.
The ClickHouse version is held at the one Plausible's own compose file ships,
which is the version Plausible tests against.

## Data and backups

Accounts and sites are in the PostgreSQL database; back it up from the database's
page in Miabi. Events are in the `events` volume, so back that up too, or you
lose your analytics history.
