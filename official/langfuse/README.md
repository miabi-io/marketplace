# Langfuse

An open-source LLM engineering platform: trace every LLM call, tool call and
agent step in your app, score outputs with evaluations and annotations, manage
and version prompts, run datasets and experiments, and watch cost, latency and
quality metrics. SDKs for Python and JavaScript, plus OpenTelemetry, LangChain,
LlamaIndex, LiteLLM and many more integrations.

## What gets created

- `web` (image `langfuse/langfuse:4.101.0`) on port 3000: the UI and API. It
  runs PostgreSQL and ClickHouse migrations on start.
- `worker` (image `langfuse/langfuse-worker:4.101.0`), internal: processes
  ingested events in the background
- `clickhouse` (image `clickhouse/clickhouse-server:26.3.62.3`), internal: stores
  traces, observations and scores
- `minio` (image `cgr.dev/chainguard/minio`), internal: S3-compatible storage for
  raw events and media
- A PostgreSQL 17 database (`db`) and a dedicated Redis 8 instance (`redis`)
- Two volumes: `clickhouse` and `s3`
- A route for the **Public URL** when its domain belongs to this workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | The address people visit, e.g. `https://langfuse.example.com`, with no trailing slash. |
| **Admin e-mail / password** | Created on first start along with a `Default` organization and project. Leave the password blank to auto-generate it. |
| **Project API key** | The Default project's keys are `pk-lf-<value>` (public) and `sk-lf-<value>` (secret). Leave blank to auto-generate. |
| **Disable sign-up** | On by default: invite people from the organization settings. |
| **Secret seed, session secret, API key salt, ClickHouse and object storage passwords** | Leave blank to auto-generate. Never change the seed or the salt once set. |

## After install

Sign in with the admin account. Point an SDK at the Public URL with the project's
keys:

```sh
LANGFUSE_HOST=<Public URL>
LANGFUSE_PUBLIC_KEY=pk-lf-<project key>
LANGFUSE_SECRET_KEY=sk-lf-<project key>
```

**LiteLLM**, also in this marketplace, can send every request to Langfuse with
its `langfuse` callback.

## Limitations

- Object storage is internal, so multi-modal media (images, audio, attachments)
  that SDKs upload directly to S3 won't work. Text tracing, evaluations and
  prompts are unaffected. For media, point the `LANGFUSE_S3_MEDIA_UPLOAD_*`
  variables at an S3 bucket reachable from your clients.
- This is a five-service stack: give the node at least 4 GB of free memory,
  most of it for ClickHouse.

## Data and backups

Users, projects, prompts and settings are in PostgreSQL. Traces and scores are
in the `clickhouse` volume, and raw events in the `s3` volume. Back up all three.
