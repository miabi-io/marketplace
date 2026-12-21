# Outline

A fast, collaborative knowledge base: real-time editing in Markdown, nested
collections, full-text search, comments, version history and granular sharing.
People sign in through your own OpenID Connect provider.

## What gets created

- One application (`outline`, image `outlinewiki/outline:1.14.0`) on port 3000.
  It runs database migrations on start.
- A PostgreSQL 17 database (`db`) for documents, users and settings
- A dedicated Redis 8 instance (`redis`) for collaboration and background jobs
- One volume, `data` → `/var/lib/outline/data`, for uploads and attachments
- A route for the **Public URL** when its domain belongs to this workspace

## Before you install

Outline has no local passwords, so the first person signs in through an identity
provider. Create an OIDC client first, for example with the Keycloak or authentik
template:

- **Redirect URI:** `<Public URL>/auth/oidc.callback`
- **Scopes:** `openid profile email`

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | `https://` address people visit, e.g. `https://wiki.example.com`. |
| **Secret seed** | Leave blank to auto-generate. Outline's encryption and utility keys are derived from it, so never change it once set. |
| **OIDC issuer URL, client ID, client secret** | From your identity provider. Endpoints are discovered from the issuer's `/.well-known/openid-configuration`. |
| **Sign-in button label** | Text on the sign-in button, e.g. the provider's name. |
| **SMTP host, port, username, password, sender** | Optional. Enables invitations, notifications and e-mail sign-in links for existing members. |

## After install

Open the Public URL and sign in through your provider: the first person to sign
in creates the workspace and becomes its admin. Restrict who can join under
**Settings → Security**.

## Data and backups

Documents live in the PostgreSQL database; uploads live in the `data` volume.
Back up both. Redis only holds transient state.
