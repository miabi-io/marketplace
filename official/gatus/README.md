# Gatus

A health dashboard and status page for developers. Every check is a few lines of
YAML: call an HTTP, TCP, DNS, ICMP, SSH or WebSocket endpoint and assert on its
status, response time, body, headers or certificate expiry. Alerts go to Slack,
Discord, Teams, PagerDuty, ntfy, e-mail and more.

## What gets created

- One application (`gatus`, image `twinproduction/gatus:v5.38.0`) on port 8080
- One config, `config`, mounted at `/config/config.yaml`, with a first endpoint
  built from the inputs
- One volume, `data` → `/data`, holding the SQLite results history

## Inputs

| Input | Notes |
|---|---|
| **Page title** | Shown in the browser tab and page header. |
| **First endpoint name / URL** | A first check, so the page is not empty. It expects HTTP 200 in under a second and a certificate valid for at least another week. |

## After install

Attach a domain and open it to see the status page. To add endpoints, alerting or
announcements, edit `config.yaml` in the template's `config` config in Miabi and
redeploy. See the [Gatus configuration reference](https://github.com/TwiN/gatus#configuration).

## Notes

- The page is public: put the route behind authentication, or add Gatus' own
  `security` block to the config, if it should not be.
- The image has no shell, so the app has no container healthcheck. Gatus can
  monitor its own endpoint if you add one.

## Data and backups

Check history is in the `data` volume, and the config holds every check. Back up
both.
