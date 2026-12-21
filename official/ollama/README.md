# Ollama

Runs open large language models (Llama, Qwen, Gemma, Mistral, DeepSeek and
hundreds more) on your own server. Models are pulled on demand and served
through Ollama's API and an OpenAI-compatible `/v1` API.

## What gets created

- One application (`ollama`, image `ollama/ollama:0.40.25`) on port 11434
- One volume, `models` → `/root/.ollama`, holding downloaded models

## Inputs

| Input | Notes |
|---|---|
| **Keep models loaded** | How long a model stays in memory after its last request: `5m`, `1h`, or `-1` for always. |

## After install

**Don't attach a public domain.** Ollama's API has no authentication, so anyone
who reaches it can use your server's CPU and memory and pull models onto your
disk. Use it from other apps in the same workspace through its internal address,
`http://<app>:11434`.

- **Open WebUI** (this marketplace): set its Ollama URL to that address for a
  chat interface with accounts.
- **LiteLLM** (this marketplace): add models as `ollama/<model>` with that API
  base, to put Ollama behind API keys, budgets and logging.

Pull a first model from the app's terminal in Miabi:

```sh
ollama pull llama3.2:3b
```

## Resources

This template runs on CPU: there is no GPU passthrough. Small models (1B to 8B
parameters) answer at usable speed on a modern CPU. Each loaded model needs
about its file size in RAM plus 1 GB, so set a memory limit on the app that fits
the models you plan to run, and leave room on the node.

## Data and backups

Models live in the `models` volume. They can always be pulled again, so backing
them up is optional.
