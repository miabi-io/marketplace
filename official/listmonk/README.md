# listmonk

A fast, self-hosted newsletter and mailing list manager: subscriber lists with
custom attributes, campaigns with a visual or HTML editor, templates,
transactional mail, bounce handling and campaign analytics. A single Go binary on
PostgreSQL.

## What gets created

- One application (`listmonk`, image `listmonk/listmonk:v6.2.0`) on port 9000.
  It installs the schema on first start and runs migrations after every upgrade.
- A PostgreSQL 17 database (`db`) for subscribers, campaigns and settings
- One volume, `uploads` → `/listmonk/uploads`, for media uploaded to campaigns

## Inputs

| Input | Notes |
|---|---|
| **Admin username / password** | The Super Admin account created on first start. Leave the password blank to auto-generate it. |
| **Timezone** | IANA name such as `Europe/Paris`, used for scheduled campaigns. |

## After install

1. Attach a domain and sign in with the admin account.
2. Under **Settings → General**, set **Root URL** to the domain. Unsubscribe and
   archive links are built from it.
3. Under **Settings → SMTP**, add a mail server. Posta, from this marketplace,
   works well as the sender.
4. Under **Settings → Media**, keep the filesystem provider with upload path
   `/listmonk/uploads` so files land on the volume.

## Data and backups

Subscribers, campaigns and settings are in the database; uploaded media is in
the `uploads` volume. Back up both.
