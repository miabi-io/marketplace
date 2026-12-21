# PocketBase

An open-source backend in a single binary: an embedded SQLite database with
realtime subscriptions, user and OAuth2 authentication, file storage, a REST API
and an admin dashboard. Extend it with JavaScript hooks.

The image is the community-maintained `ghcr.io/muchobien/pocketbase`, which
packages the official PocketBase release binaries; PocketBase itself publishes
no container image.

## What gets created

- One application (`pocketbase`, image `ghcr.io/muchobien/pocketbase:0.43.3`)
  on port 8090
- Three volumes: `data` → `/pb_data` (database and uploaded files), `public` →
  `/pb_public` (static files served at `/`) and `hooks` → `/pb_hooks`
  (JavaScript hooks and migrations)

## Inputs

| Input | Notes |
|---|---|
| **Superuser e-mail / password** | The dashboard superuser. It is created, or its password reset, on every start, so to change the password, change the input and redeploy. |

## After install

Attach a domain and open `/_/` to reach the dashboard. Create collections there;
the API is served under `/api/`.

## Notes

- PocketBase is pre-1.0 and its upgrades can need manual migration steps. Read
  the release notes before raising the version.
- SQLite runs on one node: keep a single replica.

## Data and backups

Everything lives in the `data` volume. Back it up, or use the dashboard's
**Settings → Backups** to write backups to S3.
