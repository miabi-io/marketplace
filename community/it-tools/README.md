# IT-Tools

Over 80 small tools for developers and ops people in one web app: JWT and
base64 decoders, hash and UUID generators, cron and chmod calculators, JSON,
YAML and SQL formatters, network and colour converters, and more.

## What gets created

- One application (`it-tools`, image `corentinth/it-tools:2024.10.22-7ca5933`)
  on port 80. It serves the static web app with nginx and needs almost no memory.

## After install

Attach a domain and open it. No account is needed.

## Notes

- Every tool runs in the visitor's browser: what you paste is not sent to the
  server.
- This is in the community tier because upstream has not published a release in
  the last 12 months.

## Data and backups

Nothing is stored on the server, so there is nothing to back up.
