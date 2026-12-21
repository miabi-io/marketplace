# Firefly III

A personal finance manager: track expenses and income across accounts and
currencies, set budgets, manage bills and piggy banks, write rules that
categorise transactions automatically, and import from banks with the
separate Data Importer.

## What gets created

- `firefly` (image `fireflyiii/core:version-6.7.23`) on port 8080. It migrates
  its database on start.
- `cron` (image `alpine:3.25`), which calls Firefly III's cron endpoint every
  day at 03:00 UTC to create recurring transactions, run auto-budgets and send
  bill reminders
- A PostgreSQL 17 database (`db`)
- One volume, `upload`, for attachments
- A route for the **Public URL** when its domain belongs to this workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | The address Firefly III is served on, e.g. `https://money.example.com`. |
| **Site owner e-mail** | Shown on error pages and used for security notifications. |
| **Application key** | Leave blank to auto-generate. Encrypts stored data, so never change it once set. |
| **Cron token** | Leave blank to auto-generate. |
| **Time zone** | e.g. `Europe/Paris`. |
| **SMTP host, port, username, password, sender** | Optional. Without them, e-mails are only written to the log. |

## After install

Open the Public URL and register: the first account becomes the administrator.
Further registrations can be turned off under **Options → Administration**.

## Data and backups

Everything except attachments is in the PostgreSQL database; back it up from the
database's page in Miabi. Attachments live in the `upload` volume.
