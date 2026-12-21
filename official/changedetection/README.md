# changedetection.io

Watches web pages and tells you when they change: content updates, restocks,
price drops, new jobs or legal notices. Filter by CSS, XPath or JSON path,
compare visually, and send notifications through e-mail, Slack, Discord,
Telegram, ntfy and many more services (via Apprise).

## What gets created

- One application (`changedetection`, image
  `ghcr.io/dgtlmoon/changedetection.io:0.71.4`) on port 5000
- One volume, `datastore` → `/datastore`, holding watches, history and snapshots
- With **Chrome browser** on: an internal application (`browser`, image
  `dgtlmoon/sockpuppetbrowser:0.0.5`) running headless Chrome for watches that
  need JavaScript

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | Optional, e.g. `https://changes.example.com`. Notifications link back to it. |
| **Chrome browser** | Off by default. Turn it on to fetch JavaScript-rendered pages, take screenshots and use the visual selector. Then pick **Playwright Chromium** as the fetch method on those watches. |

## After install

Attach a domain and open it, then **set a password right away under
Settings → General**. Until you do, anyone who reaches the address can see and
change your watches.

## Data and backups

Everything lives in the `datastore` volume. Back it up, or use **Backups** in
the app to download a zip.
