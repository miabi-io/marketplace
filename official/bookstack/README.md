# BookStack

A simple, opinionated wiki: documentation is organised into shelves, books,
chapters and pages, edited in a WYSIWYG or Markdown editor, with revisions,
full-text search, roles and permissions, and optional SSO (OIDC, SAML, LDAP).

## What gets created

- One application (`bookstack`, image `lscr.io/linuxserver/bookstack:26.12.1`)
  on port 80. It runs database migrations on start.
- A MySQL 8.4 database (`db`) for content, users and settings
- One volume, `config` → `/config`, for uploads, logs and the `.env` overrides
- A route for the **Public URL** when its domain belongs to this workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | The address people visit, e.g. `https://docs.example.com`, with no trailing slash. |
| **App key** | Leave blank to auto-generate. It encrypts sessions and stored secrets, so never change it once set. |
| **Timezone** | IANA name such as `Europe/Paris`. |

## After install

Open the Public URL and sign in with BookStack's default account,
**`admin@admin.com` / `password`**, then **change both right away** under
**My Account**: the default is public knowledge.

Mail, SSO and other settings are environment variables: add them to the
application's environment in Miabi (see BookStack's `.env.example.complete`).

## Data and backups

Pages, users and settings are in the database; uploaded images and attachments
are in the `config` volume. Back up both.
