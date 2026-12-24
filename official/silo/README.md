# Silo

S3-compatible object storage with a full web console: buckets, versioning,
lifecycle rules, access keys and policies. Silo is a fork of MinIO maintained by
PGSTY, the team behind Pigsty, since MinIO stopped publishing its community edition. It keeps
MinIO's S3 API, settings and data format. It is not affiliated with MinIO, Inc.

## What gets created

- One application (`silo`, image `pgsty/silo:RELEASE.2026-12-16T00-00-00Z`) with
  the S3 API on port 9000 and the web console on port 9001
- One volume, `data` → `/data`, holding every bucket and object

## Inputs

| Input | Notes |
|---|---|
| **Root user** / **Root password** | The administrator account. Leave the password blank to auto-generate it. |
| **Console URL** | Optional. A domain for the web console, routed to port 9001. |
| **S3 API URL** | Optional. A domain for S3 clients outside the workspace, routed to port 9000. |

The two URLs need different hostnames. A route is created for each one whose
domain belongs to your workspace; otherwise add it yourself after install.

## After install

Open the console and sign in with the root account. Create a bucket and an
access key for each app, and keep the root account for administration.

Apps in the same workspace need no domain. Point their S3 settings at:

| Setting | Value |
|---|---|
| Endpoint | `http://<app>:9000` |
| Region | `us-east-1` |
| Path-style addressing | on |

The image includes the `mcli` command-line client. From the app's terminal:

```sh
mcli alias set local http://127.0.0.1:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD"
mcli mb local/backups
```

### Share links from the console

Links created with **Share** use an internal address by default. Once the S3
domain works, set `MINIO_SERVER_URL` on the app to the S3 API URL. The console then
signs in through that address too, so it must be reachable from the server itself
with a trusted certificate, or console logins fail.

## Coming from MinIO

Copy the buckets with `mcli mirror`, then point your apps at the new endpoint.
Users, access keys and policies are not part of the mirror, so recreate them. Silo
can also open an existing MinIO data volume; read the
[migration guide](https://silo.pgsty.com/compatibility/migration/) and take a
backup first.

## Data and backups

This is a single server with a single drive: there is no redundancy beyond the
volume itself. Back up the `data` volume, or mirror important buckets to another
S3 service. Read the [release notes](https://silo.pgsty.com/release/silo/) before
upgrading, since a newer release can update metadata that an older one cannot read.
