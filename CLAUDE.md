# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

raycast2api is a Go relay server that exposes Raycast AI as an OpenAI-compatible API. Clients send requests in OpenAI format, the server translates them to Raycast's format, proxies to Raycast's backend, and translates responses back to OpenAI format. Supports both streaming (SSE) and non-streaming responses.

## Build & Run

```bash
go build                  # Build binary
./raycast2api             # Run (requires RAYCAST_BEARER_TOKEN env var)
go mod tidy               # Sync dependencies
docker compose up -d      # Run via Docker (reads .env)
```

No tests exist in this codebase. No linter is configured.

## Environment Variables

- `RAYCAST_BEARER_TOKEN` (required) — Raycast API auth token
- `API_KEY` (optional) — comma-separated client auth keys; if unset, no auth required
- `PORT` (optional, default `8080`) — server listen port

## Architecture

All application code lives in the `service/` package. `main.go` is a thin entry point that calls `service.InitConfig()` and `service.Router()`.

**Request flow:**
```
Client (OpenAI format) → Gin router → Auth middleware → Handler
  → convertMessages() (OpenAI→Raycast format)
  → HTTP POST to backend.raycast.com
  → parseSSEResponse() / handleStreamingResponse()
  → Response (OpenAI format) → Client
```

**Key files:**
- `service/config.go` — Config struct, env loading, constants (API URLs, User-Agent, cache TTL), API key validation, Raycast header construction
- `service/router.go` — Gin route setup and middleware (CORS, auth, logging)
- `service/handlers.go` — HTTP handlers for `/v1/chat/completions`, `/v1/models`, `/v1/refresh-models`
- `service/types.go` — Request/response structs for both OpenAI and Raycast formats
- `service/models.go` — Model cache with 6-hour TTL, thread-safe (RWMutex), fetches from Raycast API with fallback to expired cache
- `service/utls.go` — Message format conversion, SSE parsing, streaming/non-streaming response handling

**API routes:**
- `POST /v1/chat/completions` — Chat completions (streaming and non-streaming)
- `GET /v1/models` — List models (cached)
- `GET /v1/refresh-models` — Force model cache refresh
- `GET /health` — Health check

## Protocol Translation Details

OpenAI messages use `role`/`content` fields; Raycast uses `author`/`content`. System messages become `system_instruction` in Raycast format. The first system message is extracted separately; only user/assistant messages are forwarded in the messages array. Responses parse Raycast SSE events back into OpenAI `chat.completion` objects.

## Dependencies

Minimal: only Gin (HTTP framework) and google/uuid. No database, no ORM, no external services beyond the Raycast backend API.
