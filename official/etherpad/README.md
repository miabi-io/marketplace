# Etherpad

A real-time collaborative editor. Open a pad, share the link, and everyone types in the
same document at once, with colours for each author, chat and full history.

## What gets created

- One application (`etherpad`, image `etherpad/etherpad:3.6.0`) on port 9001
- A PostgreSQL database with the pads
- Two volumes: `plugins` (installed plugins) and `var` (runtime files)
- A route for the **Public URL** when its domain belongs to this workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | The address Etherpad is served on, e.g. `https://pad.example.com`. |
| **Site title** | Shown in the browser tab. |
| **Require a login** | Visitors sign in as `user` before they can open a pad. |
| **User / Admin password** | Passwords of the shared `user` account and the `admin` account. |
| **Sign-in key** | Protects Etherpad's own sign-in service. |

## After install

Open the Public URL and create a pad. Plugins, pads and settings are managed at
`/admin`: sign in as `admin`. Generated passwords are in the application's
`ADMIN_PASSWORD` and `USER_PASSWORD` variables.

## Notes

- **Without a login, anyone who can reach the site can create pads**, and can edit any
  pad whose name they know. Turn on **Require a login** for a private site.
- With a login required, the browser asks for the name and password. Enter `admin`
  there to open `/admin`.
- Settings changed in `/admin` are lost when the app is redeployed. Set the matching
  environment variable instead. Plugins are kept.
- To change the address later, update `PUBLIC_URL`, `SSO_ISSUER`, `ADMIN_REDIRECT` and
  `USER_REDIRECT` together.

## Data and backups

Back up the database, which holds every pad and its history.
