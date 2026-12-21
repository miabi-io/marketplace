# NATS

A lightweight, high-performance messaging server. Core NATS gives you pub/sub,
request/reply and queue groups; JetStream adds persistent streams with
at-least-once and exactly-once delivery, plus key-value and object stores.

## What gets created

- One application (`nats`, image `nats:2.15.4-alpine`) with the client port 4222
  and the HTTP monitoring port 8222
- One config, `nats`, mounted at `/etc/nats/nats-server.conf`, with token
  authentication and JetStream on
- One volume, `data` → `/data`, holding JetStream streams and stores

## Inputs

| Input | Notes |
|---|---|
| **Client token** | Every client must present it. Leave blank to auto-generate. |
| **JetStream disk limit** | Maximum disk space for streams, e.g. `5G`. |

## After install

NATS is for apps inside this workspace: connect to
`nats://<token>@<app>:4222`, or pass the token through your client library's
token option. With the `nats` CLI:

```sh
nats --server nats://<token>@<app>:4222 pub demo hello
```

The client protocol is TCP, so it is not reachable through an HTTP domain. Don't
attach a domain to the monitoring port either: it shows connection details
without authentication.

To add users, accounts or a cluster, edit `nats-server.conf` in the `nats`
config in Miabi and redeploy.

## Data and backups

JetStream data is in the `data` volume. Back it up, or use `nats stream backup`
for consistent per-stream backups.
