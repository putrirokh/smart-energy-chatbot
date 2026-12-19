# ⚡ Smart Home Energy Assistant

[![CI](https://github.com/putrirokh/smart-energy-chatbot/actions/workflows/ci.yml/badge.svg)](https://github.com/putrirokh/smart-energy-chatbot/actions/workflows/ci.yml)

A chatbot that answers questions about smart-home energy data — in your terminal or browser — powered by a **local LLM** running through [Ollama](https://ollama.com). Ask things like *"How much energy does the TV use in total?"* and get answers that cite the exact table rows they came from, plus energy-saving tips grounded in statistics computed from the data.

![Web chat demo](docs/screenshots/03-recommendations.png)

## Features

- **Terminal chat (REPL)** — ask questions about the loaded CSV, `tips` for recommendations, `exit` to leave.
- **Web chat UI** — embedded into the binary with `go:embed`; chat bubbles, thinking indicator, sample questions, conversation history.
- **Verifiable answers** — the model must show which rows it used, so every number is checkable against the data.
- **Grounded recommendations** — totals, per-appliance and top-consumer statistics are computed in Go *first*, then fed to the model, so tips are based on real numbers.
- **Fully offline** — the model runs on your machine; no API keys, no quotas, no paywalls.
- **Tested offline** — `go test ./...` needs no network, no credentials, and no `.env` file.

## Architecture

```mermaid
flowchart TD
    CSV["data-series.csv"] --> P["internal/energy - CSV loader"]
    P --> T["in-memory table"]
    T --> ST["internal/energy - ComputeStats"]
    T --> CLI["internal/chat - terminal chat"]
    T --> SRV["internal/chat - web chat + JSON API"]
    ST --> REC["internal/ai - Recommender"]
    CLI --> AI["internal/ai - OllamaClient"]
    SRV --> AI
    REC --> AI
    AI --> OLL["Ollama server - local model"]
    OLL --> ANS["answers with evidence"]
    OLL --> TIPS["energy-saving tips"]
```

The AI backend sits behind two small interfaces (`AskClient`, `TipGenerator`), so callers never touch HTTP directly and any future backend can plug in without changing the app.

## Quickstart

**Prerequisites:** [Go 1.22+](https://go.dev/dl/) and [Ollama](https://ollama.com/download).

```bash
# 1. Pull the model (about 2 GB, one time)
ollama pull qwen2.5:3b-instruct

# 2. Terminal chatbot
go run ./cmd/smartenergy

# 3. Or the web chat
go run ./cmd/smartenergy -web
# → http://localhost:8080
```

Any CSV with the columns `Date,Time,Appliance,Energy_Consumption,Room,Status` works; point at another file with `-data path/to/file.csv`.

### Configuration (optional)

Copy `.env.example` to `.env` and adjust:

| Variable | Default | Meaning |
|---|---|---|
| `OLLAMA_URL` | `http://localhost:11434` | Address of your Ollama server |
| `OLLAMA_MODEL` | `qwen2.5:3b-instruct` | Any model you pulled — `qwen2.5:7b-instruct` gives higher-quality answers |

## Example session

```text
You> How much energy does the TV use in total?
AI: Rows used: TV 0.8 (On), TV 0.8 (On), TV 0.8 (On), TV 0.8 (On), TV 0.8 (Off).
    Total: 0.8 + 0.8 + 0.8 + 0.8 + 0.8 = 4.0.

You> tips
AI: Based on the energy consumption data provided, here are three practical tips
    to reduce energy consumption:
    1. Reduce Refrigerator Consumption: The refrigerator accounts for the highest
       consumption at 28.80 kWh, accounting for over 88% of the total energy usage...
```

## Web API

| Method | Path | Purpose |
|---|---|---|
| `POST /api/chat` | `{"question": "..."}` → `{"answer": "..."}` | Ask about the data |
| `POST /api/recommend` | → `{"tips": "..."}` | Energy-saving tips grounded in stats |
| `GET /api/history` | → last 50 exchanges | Conversation history |
| `GET /api/health` | → `{"status": "ok"}` | Liveness |

## Testing

```bash
go test ./...
```

The tests run against `httptest` fake servers — no network, no credentials, no `.env` required, so they pass in CI as-is.

## Docker

```bash
docker build -t smart-energy .
docker run -p 8080:8080 -e OLLAMA_URL=http://host.docker.internal:11434 smart-energy
```

`host.docker.internal` lets the container reach the Ollama server running on your host machine. The web UI is embedded in the binary, so the image stays tiny.

## Project structure

```text
cmd/smartenergy/       entry point - flags, wiring
internal/energy/       CSV loading, parsing, statistics
internal/ai/           Ollama client + recommender (Ask / Generate interfaces)
internal/chat/         terminal REPL, web server + handlers
internal/web/          embedded chat UI (plain HTML/JS)
docs/                  original assignment brief, screenshots
```

## Challenges & what I learned

- **The course API was retired.** This project originally used Google's TAPAS model through HuggingFace's free serverless inference API. That endpoint no longer exists and HuggingFace's inference is credit-gated now, so I migrated to a local Ollama model. Because the rest of the app only knows a small `Ask(table, question)` interface, swapping backends was one new file — and the original TAPAS implementation is still visible in the git history.
- **Small models fumble arithmetic.** The 3B model summed the TV's energy as "8 units" when the real answer is 4.0. Forcing it to *list every matching row, then add step by step* — with a worked example in the prompt — fixed it completely.
- **Instructions belong in the system role.** Sending the recommendation prompt as a user message confused the model; the same content as a system message works. Small local models anchor hard on the system message.
- **A BOM broke command matching.** Piped stdin on Windows can carry a UTF-8 BOM, which made `"tips"` arrive as `﻿tips` and fall through to the model as a question. I found it by dumping the actual HTTP request the app sent; the fix is one `TrimPrefix` plus a test.
- **Go 1.22 routing subtlety.** After mounting the static file handler on `/`, `GET /api/chat` returned 404 instead of 405, because the catch-all shadowed the method-specific route — the wrong method has to be registered explicitly.
- **Cold starts are real.** Ollama unloads models after roughly five idle minutes, so the first request pays model-load time; the client uses a generous timeout instead of failing.
- **LLMs are stochastic by default.** The same question sometimes skipped a row and returned 3.2 instead of 4.0. Setting `temperature` to 0 made responses deterministic — same table and question, same answer, every time.

## License

[MIT](LICENSE) — © Putri Rokhmayati
