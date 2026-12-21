# Infisical

An open-source secrets management platform: store secrets per project and
environment, sync them to apps, CI and cloud providers, inject them with the
CLI, rotate database credentials, and keep versions and audit logs of every
change. An alternative to HashiCorp Vault and Doppler.

## What gets created

- One application (`infisical`, image `infisical/infisical:v0.167.29`) on port
  8080, serving the web app and API. It migrates its database on start.
- A PostgreSQL 17 database (`db`) holding the encrypted secrets
- A dedicated Redis 8 instance (`redis`) for queues and caching
- A route for the **Public URL** when its domain belongs to this workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | `https://` address, e.g. `https://secrets.example.com`. |
| **Root encryption key** | Encrypts every secret. Leave blank to auto-generate, then **store a copy outside Miabi**: a database backup is useless without it. |
| **Auth secret** | Signs sessions and tokens. Leave blank to auto-generate. |
| **SMTP host, port, username, password, sender** | Optional, but invitations and e-mail verification need them. |

## After install

Open the Public URL and sign up: the first account becomes the instance admin.
Then, under **Server Admin**, turn off open sign-ups if only invited people
should join.

## Data and backups

Secrets are in the PostgreSQL database, encrypted with the root encryption key.
Back up the database from its page in Miabi, and keep the key with the backup
plan. Redis holds only transient state.
