# Glance

A fast dashboard that puts feeds, releases, weather, bookmarks and service checks on
one page. Everything is configured in one YAML file.

## What gets created

- One application (`glance`, image `glanceapp/glance:v0.8.9`) on port 8080
- One config, `config`, mounted at `/app/config/glance.yml`, with a starter page
- A route for the **Public URL** when it's set and its domain belongs to this
  workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | Optional. The address Glance is served on, e.g. `https://start.example.com`. |
| **Username / Password** | Sign-in for the dashboard. |
| **Session key** | Signs login sessions. Changing it signs everyone out. |
| **Weather location** | Optional. Adds a weather widget for this place, e.g. `Berlin, Germany`. |

## After install

Open Glance and sign in. A generated password is in the application's
`GLANCE_PASSWORD` variable. To change it, edit the variable and redeploy.

The starter page has a calendar, search, Hacker News and release feeds. To make it
yours, edit `glance.yml` in the template's `config` config in Miabi and redeploy. See
the [configuration reference](https://github.com/glanceapp/glance/blob/main/docs/configuration.md).

Keep tokens out of the file: add them as secret variables on the application and
refer to them as `${MY_TOKEN}`.

## Notes

- To make the page public, delete the `auth` block.
- GitHub limits anonymous requests, which the releases widget can hit. Set its
  `token` option to raise the limit.
- The Docker containers widget needs the Docker socket, which isn't available here.

## Data and backups

Glance keeps its content in the config, so there is no volume to back up.
