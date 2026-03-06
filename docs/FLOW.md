# Chat completion request flow

This document describes how a request from the SDK (or any client) flows through the gateway until a response is returned.

## High-level flow

```
User signs in (your auth system)
        │
        ▼
Client sends: POST /v1/chat/completions
  + Authorization: Bearer <token>
  + Body: { "model": "gpt-4o-mini", "messages": [...] }
        │
        ▼
┌───────────────────────────────────────────────────────────────────┐
│ 1. AUTH                                                            │
│    • Read token from Authorization header                          │
│    • Validate token (JWT/session → user identity)                 │
│    • Put user ID in context for downstream                        │
│    • Reject with 401 if missing/invalid                            │
└───────────────────────────────────────────────────────────────────┘
        │
        ▼
┌───────────────────────────────────────────────────────────────────┐
│ 2. RESOLVE MODEL → PROVIDER                                        │
│    • Use "model" from request body to decide where to forward      │
│    • If not specified: use default model or return 400             │
│    • Result: provider name (e.g. "openai", "anthropic")            │
└───────────────────────────────────────────────────────────────────┘
        │
        ▼
┌───────────────────────────────────────────────────────────────────┐
│ 3. GET USER'S API KEY FOR THAT PROVIDER                           │
│    • Look up: this user + this provider → API key                 │
│    • Stored when user uploads/adds API keys in settings            │
│    • If not found → 400/402 "Please add your API key for <provider>"│
└───────────────────────────────────────────────────────────────────┘
        │
        ▼
┌───────────────────────────────────────────────────────────────────┐
│ 4. CALL PROVIDER & RETURN                                          │
│    • Build provider client with user's API key                     │
│    • Forward request to provider (e.g. OpenAI)                     │
│    • Return OpenAI-compatible response to client                   │
└───────────────────────────────────────────────────────────────────┘
```

## Where each step lives in code

| Step | Component | Current state | Later |
|------|-----------|---------------|--------|
| 1. Auth | `internal/auth/middleware.go` | Reads Bearer token, puts token (and user ID) in context | Validate JWT/session, resolve token → user ID from DB |
| 2. Model → provider | `internal/providers/resolver.go` | Model string → provider name (e.g. gpt* → openai) | Add more models/providers, config or DB |
| 3. User's API key | `internal/keys/store.go` | Stub: returns env key for "openai" | DB table: user_id, provider, encrypted key |
| 4. Call provider | `internal/api/handler.go` + `internal/providers/` | Handler gets provider from factory with user key, calls ChatCompletion | Same flow; add more provider adapters |

## Request/response

- **Request:** Same as OpenAI chat completions (model, messages, optional params).
- **Response:** OpenAI-compatible JSON so clients can use the same SDK.

## Extensibility

- **Sign-in:** Auth middleware will validate token and set `UserID` in context; handler and key store use that.
- **Default model:** Resolver can return a default model when request omits `model`.
- **Multiple providers:** Resolver maps model to provider name; factory returns the right `Provider`; key store returns key per (user, provider).
