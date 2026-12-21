# LiteLLM

An LLM gateway: one OpenAI-compatible API in front of OpenAI, Anthropic, Azure,
Bedrock, Vertex, Mistral, Groq, Ollama and 100+ other providers. Hand out
virtual keys per team or app with budgets and rate limits, set fallbacks and
load balancing between models, and track spend and usage in the admin UI.

## What gets created

- One application (`litellm`, image `ghcr.io/berriai/litellm:v1.114.2`) on port
  4000, serving the API and the admin UI at `/ui`. It migrates its database on
  start.
- A PostgreSQL 17 database (`db`) for keys, teams, models, budgets and spend logs
- A route for the **Public URL** when one is given and its domain belongs to this
  workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | Optional, e.g. `https://llm.example.com`. |
| **Master key** | The admin API key. Clients send `sk-` followed by this value. Leave blank to auto-generate. |
| **Salt key** | Encrypts provider API keys stored in the database. Leave blank to auto-generate, and never change it, or stored keys become unreadable. |
| **Admin UI username / password** | Sign-in for `/ui`. Leave the password blank to auto-generate it. |

## After install

1. Open `/ui` and sign in.
2. Under **Models**, add a model with its provider and API key. Models are kept
   in the database, so no config file is needed.
3. Under **Virtual Keys**, create a key for each app or team, then point any
   OpenAI client at `<Public URL>/v1` with that key.

To serve local models, install **Ollama** from this marketplace and add models
as `ollama/<model>` with API base `http://<ollama app>:11434`.

## Data and backups

Everything is in the PostgreSQL database. Back it up from the database's page in
Miabi, together with the salt key.
