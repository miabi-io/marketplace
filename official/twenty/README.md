# Twenty

An open-source CRM: companies, people and opportunities out of the box, plus
custom objects and fields, table and kanban views, workflows, e-mail and
calendar sync, and a GraphQL and REST API.

## What gets created

- `server` (image `twentycrm/twenty:v2.74.0`) on port 3000, serving the app and
  the API. It creates and migrates its database schema on start.
- `worker`, the same image running background jobs. It starts once the server
  is healthy.
- A PostgreSQL 17 database (`db`) for all CRM data
- A dedicated Redis 8 instance (`redis`) for the cache and job queues
- One volume, `storage`, shared by both apps for uploaded files
- A route for the **Public URL** when its domain belongs to this workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | The address Twenty is served on, e.g. `https://crm.example.com`. |
| **Encryption key** | Leave blank to auto-generate. Encrypts tokens and connected-account credentials, so never change it once set. |
| **SMTP host, port, username, password, sender** | Optional. Without them, invitations and e-mail verification are only written to the log. |

## After install

Open the Public URL and sign up: the first account creates the workspace and
becomes its admin. Invite teammates under **Settings → Members**. To sync
Gmail or Microsoft 365 mailboxes and calendars, add the OAuth client settings
from Twenty's self-hosting docs to both apps' environment.

The first start takes a few minutes while the schema is created.

## Data and backups

CRM data lives in the PostgreSQL database; uploaded files live in the `storage`
volume. Back up both. Redis only holds cache and queue state.
