# Trilium Notes

A note-taking app for large personal knowledge bases. Notes form a tree and can
appear in several places at once. It supports rich text, code, diagrams and
encrypted notes.

## What gets created

- One application (`trilium`, image `triliumnext/trilium:v0.109.1`) on port 8080
- One volume, `data` → `/home/node/trilium-data`, with the notes database, its
  automatic backups and the configuration
- A route for the **Public URL** when it's set and its domain belongs to this
  workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | Optional. The address Trilium is served on, e.g. `https://notes.example.com`. Desktop apps sync with the same address. |

## After install

Open Trilium and finish the setup **straight away**: until a password is set, anyone
who can reach the page can claim it. Start a new document, or sync from an existing
desktop app.

To sync a desktop app, enter the Public URL under **Options → Sync** in the desktop
app. Keep the desktop and server versions the same, since sync can fail between
different versions.

## Notes

- Trilium is a single-user app. It has one password and no separate accounts.
- To change advanced settings, edit `config.ini` in the `data` volume and restart.

## Data and backups

Everything is in the `data` volume. Losing the password means losing the encrypted
notes, so keep it somewhere safe.
