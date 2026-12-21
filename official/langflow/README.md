# Langflow

A visual builder for AI agents and retrieval-augmented generation (RAG): drag
models, prompts, tools, memory and vector stores onto a canvas, test the flow in
the built-in playground, then serve it as an API endpoint or an MCP server.
Every component is Python you can open and edit.

## What gets created

- One application (`langflow`, image `langflowai/langflow:1.14.1`) on port 7860
- A PostgreSQL 17 database (`db`) for flows, users, messages and stored variables
- One volume, `data` → `/app/langflow`, for uploaded files, logs and cache
- A route for the **Public URL** when one is given and its domain belongs to
  this workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | Optional, e.g. `https://flows.example.com`. |
| **Admin username / password** | The superuser. Leave the password blank to auto-generate it. |
| **Secret key** | Encrypts API keys and credentials stored in flows. Leave blank to auto-generate, and never change it once set. |

## After install

Sign in with the admin account. Add provider keys under **Settings → Global
Variables**, then start from a template on the home page. New sign-ups are
created inactive, so an admin must approve them under **Admin Page**.

To run local models, point an Ollama component at **Ollama** from this
marketplace (`http://<app>:11434`), or an OpenAI component at **LiteLLM**.

## Requirements

- The image needs an x86-64-v3 CPU (AVX2), which any server CPU from the last
  ten years has. On older CPUs it exits at start with
  `CPU does not support x86-64-v3`.
- Langflow is large: allow 2 GB of memory and about 3 minutes for the first
  start.

## Data and backups

Flows, users and variables are in the PostgreSQL database; uploaded files are
in the `data` volume. Back up both, together with the secret key.
