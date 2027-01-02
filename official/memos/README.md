# Memos

A lightweight place for quick notes. Write in Markdown, find notes by tag or search,
attach files, and keep each note private or share it.

## What gets created

- One application (`memos`, image `neosmemo/memos:26.11.3`) on port 5230
- One volume, `data` → `/var/opt/memos`, with the SQLite database and attachments
- A route for the **Public URL** when it's set and its domain belongs to this
  workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | Optional. The address Memos is served on, e.g. `https://memos.example.com`. Used in links and single sign-on. |

## After install

Open Memos and create an account **straight away**: the first account is the
administrator. Then check in the settings whether other people may sign up.

## Data and backups

Everything is in the `data` volume, unless you move attachments to S3 storage in the
settings.
