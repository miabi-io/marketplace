# Healthchecks

A dead man's switch for cron jobs and background tasks. Each check has a unique
ping URL; your job calls it when it runs, and Healthchecks alerts you when a ping
is late, missing or reports a failure. Alerts go to e-mail, Slack, Discord,
Telegram, ntfy, webhooks, PagerDuty and more.

## What gets created

- One application (`healthchecks`, image `healthchecks/healthchecks:v5.1`) on
  port 8000. It runs migrations, creates the admin account on first start, and
  runs the alert and report senders alongside the web server.
- A PostgreSQL 17 database (`db`) for checks, pings and accounts
- A route for the **Public URL** when its domain belongs to this workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | The address Healthchecks is served on, e.g. `https://hc.example.com`, with no trailing slash. Ping URLs are `<Public URL>/ping/<uuid>`. |
| **Site name** | Shown in the page header and e-mails. |
| **Admin e-mail / password** | A superuser created on first start. Leave the password blank to auto-generate it. |
| **Secret key** | Signs sessions. Leave blank to auto-generate. |
| **Open registration** | Off by default. Sign-up works through e-mailed links, so it needs SMTP. |
| **Sender address, SMTP host, port, username, password** | Leave the host blank to run without mail. Port 465 uses implicit TLS, any other port STARTTLS. |

## After install

Open the Public URL, choose **Sign in with password**, and use the admin e-mail
and password. Create a check, then call its ping URL at the end of your job, for
example `curl -fsS -m 10 --retry 5 <ping URL>`.

Miabi CronJobs can ping it the same way, as the last step of their command.

## Data and backups

Everything is in the PostgreSQL database. Back it up from the database's page in
Miabi.
