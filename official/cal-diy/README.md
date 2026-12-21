# Cal.diy

Scheduling and booking pages: share a link, let people pick a free slot from
your connected calendars, and collect bookings with confirmations, reminders and
video links. Cal.diy is the MIT-licensed community edition of Cal.com, with the
enterprise features (teams, organizations, insights, workflows, SSO) removed.

Upstream describes Cal.diy as intended for personal, non-production use.

## What gets created

- One application (`cal`, image `calcom/cal.com:v6.2.0`) on port 3000. It
  migrates its database and seeds the app store on start, which takes a few
  minutes.
- A PostgreSQL 17 database (`db`) for users, event types and bookings
- A route for the **Public URL** when its domain belongs to this workspace

The image is published for amd64 only; ARM builds use a separate `-arm` tag.

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | The address Cal.diy is served on, e.g. `https://cal.example.com`. Booking links and calendar callbacks are built from it. |
| **Session secret, encryption key** | Leave blank to auto-generate. The encryption key protects stored calendar credentials, so never change it once set. |
| **Disable sign-ups** | On by default: only the admin can add people. |
| **SMTP host, port, username, password, sender** | Needed for booking confirmations, reminders and password resets. |

## After install

Open the Public URL: the setup page creates the admin account. Connect a
calendar under **Settings → Calendars** and create your first event type.
Google and Microsoft calendars need an OAuth client; see Cal.diy's
self-hosting docs for the extra environment variables.

## Data and backups

Everything is in the PostgreSQL database. Back it up from the database's page in
Miabi.
