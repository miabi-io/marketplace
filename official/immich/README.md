# Immich

Photo and video backup for your phone and browser, a self-hosted alternative to Google
Photos. It has automatic mobile backup, albums, sharing, a map, and search by faces,
objects and text.

## What gets created

- **server** (image `ghcr.io/immich-app/immich-server:v4.0.1`) on port 2283
- **ml** (image `ghcr.io/immich-app/immich-machine-learning:v4.0.1`), when smart search is
  on
- **postgres** (image `ghcr.io/immich-app/postgres:19-vectorchord1.5.0`): Immich needs
  this build, which includes vector search
- A dedicated Redis
- Four volumes: `photos` (originals, thumbnails and database dumps), `postgres`,
  `cache` and `models`
- A route for the **Public URL** when it's set and its domain belongs to this
  workspace

## Requirements

- At least 4 GB of free memory, or 2 GB without smart search.
- Storage for your whole library, plus about 20% for thumbnails and converted videos.
- Keep the volumes on local disks. PostgreSQL can be damaged on network storage.

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | Optional. The address Immich is served on, e.g. `https://photos.example.com`. |
| **Smart search and face recognition** | Runs the machine learning service. Turn it off on a small server. |
| **Database password** | Letters and digits only. |

## Before you upload large videos

Goma Gateway stops a request after 30 seconds by default, which cuts off large uploads. A
platform admin turns the limits off in `/etc/miabi/goma.yml`, then restarts the gateway:

```yaml
gateway:
  timeouts:
    read: 0
    write: 0
```

This applies to every site on the gateway.

## After install

1. Open Immich and create the admin account **straight away**, since whoever reaches the
   page first claims it.
2. Install the mobile app, enter the Public URL as the server address, and turn on backup.

The first searches are slow while the models are downloaded.

## Notes

- The Public URL and the machine learning address are set by variables, so they appear
  locked in Immich's settings.
- Upgrade **server** and **ml** together, always to the same version.

## Data and backups

Immich isn't a backup by itself, so keep another copy of your photos.

Back up the `photos` volume. Immich also writes a daily database dump there, in
`backups`, which you need to restore albums, people and accounts. Don't copy the
`postgres` volume while the database runs.
