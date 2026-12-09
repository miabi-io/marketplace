# Temporal

A durable execution platform. You write workflows as ordinary code with a
Temporal SDK (Go, Java, TypeScript, Python, .NET, PHP, Ruby); Temporal records
every step, so a workflow survives crashes, redeploys and outages and resumes
where it stopped. Retries, timers that last days, and waiting for a person are
built in.

Source: **[temporal.io](https://temporal.io)** · [github.com/temporalio/temporal](https://github.com/temporalio/temporal).

## What gets created

A stack of three applications:

- `server` (image `temporalio/server`): every Temporal service (frontend,
  history, matching, worker) in one container. Your workers and clients
  connect to its frontend on port **7233** (gRPC); port 7243 serves the HTTP API.
- `admin-tools` (image `temporalio/admin-tools`): migrates both databases to
  the server's schema, creates your namespace, then stays running so you can
  use the `temporal` CLI from its terminal.
- `ui` (image `temporalio/ui`) on port 8080: the Temporal Web UI.
- Two PostgreSQL 17 databases: `db` (workflow state) and `visibility`
  (search and listing), each with its own user.
- One volume, `state`, shared by `server` and `admin-tools`: it records which
  schema version has been migrated, and the server waits for it before starting.

No route is created, and no port is public.

## Inputs

| Input | Notes |
|---|---|
| **Namespace** | Created on first start; the Web UI opens on it. Create more with the CLI. |
| **Retention** | Hours a closed workflow's history is kept in that namespace (720 = 30 days). |
| **History shards** | **Fixed forever** once the cluster exists. 128 suits one server; choose more only for very high throughput. |

## After install

Connect workers and clients from apps in the same workspace to the server
app's hostname on port 7233 (shown on its page, for example
`temporal-server:7233`), with the namespace you chose.

Use the CLI from the `admin-tools` terminal; `TEMPORAL_ADDRESS` is already set:

```sh
temporal operator namespace list
temporal workflow list --namespace default
```

### Web UI access

The Web UI has **no sign-in** and shows workflow inputs and results. Don't
give it a public URL without protection: enable external access on `ui`
together with a basic-auth or access-policy middleware on its route, or keep it
internal.

## Upgrades

Each template version moves `server` and `admin-tools` together. On upgrade,
`admin-tools` migrates the schema and the new server waits until that is done.
Temporal supports upgrading one minor version at a time (1.31 → 1.32), so step
through template versions rather than skipping one.

## Limits

- One server container: it can't be scaled to several replicas as is. For
  high availability, run Temporal services separately or use Temporal Cloud.
- The frontend has no TLS or authentication; keep it on the workspace network.
