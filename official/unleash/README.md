# Unleash

Feature flag management: release features gradually, target users by
attributes or segments, run A/B tests, and turn features off instantly without a
deploy. SDKs exist for Go, Java, Node, Python, .NET, Ruby, PHP, Rust, React,
iOS, Android and more.

## What gets created

- One application (`unleash`, image `unleashorg/unleash-server:8.4.0`) on port
  4242, serving the admin UI and the client API. It migrates its database on
  start.
- A PostgreSQL 17 database (`db`) for flags, strategies, users and metrics
- A route for the **Public URL** when its domain belongs to this workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | The address Unleash is served on, e.g. `https://flags.example.com`. |
| **Admin username / password** | The admin account created on first start. Leave the password blank to auto-generate it. |

## After install

Open the Public URL and sign in with the admin account. Create a flag, then
under **Admin → API access** create a **backend** token for server SDKs or a
**frontend** token for browser and mobile SDKs, and point the SDK at
`<Public URL>/api`.

## Data and backups

Everything is in the PostgreSQL database. Back it up from the database's page in
Miabi.
