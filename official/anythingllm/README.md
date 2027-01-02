# AnythingLLM

A private AI workspace. Chat with your own documents, build agents, and use the model you
want: a local one through Ollama, or a hosted one such as OpenAI or Anthropic.

## What gets created

- One application (`anythingllm`, image `mintplexlabs/anythingllm:1.21.0`) on port 3001
- One volume, `storage` → `/app/server/storage`, with documents, chats, the built-in
  vector database and settings
- A route for the **Public URL** when it's set and its domain belongs to this
  workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | Optional. The address AnythingLLM is served on, e.g. `https://ai.example.com`. |
| **Password** | Needed to open the app. Used on the first start only; change it later in the app. |
| **Encryption key** | Signs sessions and encrypts stored credentials. Never change it. |

## After install

1. Open AnythingLLM and sign in. A generated password is in the application's
   `INITIAL_PASSWORD` variable.
2. Choose a model provider. For the **Ollama** template in the same workspace, enter its
   internal address from the Ollama app's page in Miabi, such as `http://ollama:11434`.
3. Create a workspace and add documents.

For several people, turn on multi-user mode under **Settings → Security**. It can't be
turned off again.

## Notes

- No model runs in this app itself. Documents are indexed locally with a small built-in
  model, which is downloaded on first use.
- Settings changed in the app are kept in the `storage` volume, so they survive a
  redeploy.
- Telemetry is off. Set `DISABLE_TELEMETRY` to `false` to support the project.
- To import web pages, the built-in Chromium runs without its own sandbox. Only import
  pages you trust.

## Data and backups

Back up the `storage` volume, and keep a copy of the encryption key with it.
