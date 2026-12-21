# LibreChat

An AI chat app for teams that works with many providers at once: OpenAI,
Anthropic, Google, Azure, Bedrock, Mistral, OpenRouter and any OpenAI-compatible
endpoint, including local models. It has agents with tools and MCP servers,
chat with files, code artifacts, presets, conversation forking and full-text
search across conversations.

## What gets created

- One application (`librechat`, image `ghcr.io/librechat-ai/librechat:v0.8.9`)
  on port 3080
- One internal application (`meilisearch`, image `getmeili/meilisearch:v1.35.1`)
  for conversation search
- A MongoDB 7 database (`db`) for users, conversations and settings
- Four volumes: `uploads`, `images` (avatars and generated images), `logs`, and
  `search` (the Meilisearch index)
- A route for the **Public URL** when its domain belongs to this workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | The address people visit, e.g. `https://chat.example.com`, with no trailing slash. |
| **Open registration** | On by default so you can create the first account. Turn it off afterwards (change the input or set `ALLOW_REGISTRATION=false`) if only you should add users. |
| **OpenAI / Anthropic API key** | Optional. Set one to give everyone access through your key; leave it blank and each user enters their own. |
| **Secret seed, JWT secrets, Search key** | Leave blank to auto-generate. The seed protects stored provider keys, so never change it once set. |

## After install

Open the Public URL and register: the first account becomes the admin.

To add more providers, local models (**Ollama**) or a gateway (**LiteLLM**),
add a `librechat.yaml` with `endpoints.custom` entries and point `CONFIG_PATH`
at it. **SearXNG**, also in this marketplace, can serve as the agents' web
search backend.

## Notes

The Meilisearch version is pinned to the one LibreChat's own compose file ships.
Meilisearch refuses an index built by a different version, so changing it is a
migration.

## Data and backups

Users and conversations are in MongoDB; uploads and images are in their volumes.
Back up the database and both volumes. The search index can be rebuilt.
