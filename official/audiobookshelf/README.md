# Audiobookshelf

A self-hosted audiobook and podcast server: stream to the browser or the
Android and iOS apps, sync listening progress across devices, download podcast
episodes automatically, and read e-books in the built-in reader.

## What gets created

- One application (`audiobookshelf`, image `advplyr/audiobookshelf:3.0.0`) on
  port 80
- Four volumes: `config` (database and settings), `metadata` (covers, cache and
  backups), and `audiobooks` and `podcasts` for media
- A route for the **Public URL** when it's set and its domain belongs to this
  workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | Optional. The address Audiobookshelf is served on, e.g. `https://books.example.com`. |

## After install

Open the Public URL and create the root user. Then add a library under
**Settings → Libraries** pointing at `/audiobooks` or `/podcasts`, and upload
files from the **Upload** page. Podcasts can be searched and subscribed to from
the library itself.

The mobile apps connect to the Public URL. Version 3 removed the legacy user
API tokens, so integrations need an API key from **Settings → API Keys**.

## Data and backups

Users, progress and library data live in the `config` volume; covers and
Audiobookshelf's own scheduled backups live in `metadata`. Back up both, along
with the media volumes.
