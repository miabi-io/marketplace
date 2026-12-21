# Kimai

Time tracking for freelancers and teams: track time against customers,
projects and activities, set budgets and rates, approve timesheets, and export
reports and invoices. Includes a REST API and a plugin marketplace.

## What gets created

- One application (`kimai`, image `kimai/kimai2:2.77.0`, the Apache variant) on
  port 8001. It installs or migrates its database on every start.
- A MySQL 8.4 database (`db`)
- Two volumes: `data` for invoice templates and uploads, and `plugins` for
  installed plugins
- A route for the **Public URL** when it's set and its domain belongs to this
  workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | Optional. The address Kimai is served on, e.g. `https://time.example.com`. |
| **Admin e-mail / password** | The super-admin account (user name `admin`), created on first start. Leave the password blank to auto-generate it. |
| **Time zone** | Default time zone for new users, e.g. `Europe/Paris`. |
| **Mailer DSN** | Optional Symfony mailer DSN, e.g. `smtp://user:pass@smtp.example.com:587`, for password resets and notifications. |
| **Sender address** | The From address of Kimai's e-mails. |

## After install

Sign in as `admin` with the admin password. Create customers, projects and
activities under **Administration**, then add users or enable self-registration
under **System → Settings**.

## Data and backups

Timesheets and settings live in the MySQL database; back it up from the
database's page in Miabi. Invoice templates and plugins live in the `data` and
`plugins` volumes.
