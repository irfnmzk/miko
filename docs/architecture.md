# Architecture

miko is one Go binary. It owns all state, runs coding-agent CLIs, and serves the web UI.

## Request flow

```
browser ── HTTP /api ──▶ internal/server ──▶ internal/session ──▶ internal/store (SQLite)
        ◀── WS /ws ───── Hub ◀── events ────┘        │
                                                     ▼
                                     internal/harness (interface)
                                                     │
                                     internal/harness/kiro ── internal/acp ── kiro-cli acp (stdio)
```

1. The UI sends a message with `POST /api/sessions/{id}/messages`.
2. `session.Service` saves it, starts a turn in the background and returns the user message.
3. The harness streams reply chunks back as `harness.Event`s; the service publishes them to every browser through the WebSocket hub.
4. When the turn ends, the full reply is saved as an assistant message.

## State

- `MIKO_HOME` (default `~/.miko`, `./.dev` in `make dev`) holds `miko.db`, `kiro.log` and `scratch/<session id>/`.
- miko keeps its own copy of every message, so history shows without the agent running and works the same for every harness.
- Each session stores the agent's own session id. After a restart, the next message resumes it with ACP `session/load`; the replayed history is not streamed to the UI.

## Agent process

- One `kiro-cli acp --agent-engine v3` process serves every session. It starts on first use and restarts on the next call if it died.
- It runs in its own process group; stopping miko stops the whole group.
- Permission requests are rejected until approvals exist in the UI.

## Web UI

- `web/` is a Vite+ React app. `make build` embeds `web/dist` into the binary; `make dev` runs Vite with `/api` and `/ws` proxied to the Go server.
- `web/src/api/types.ts` is generated from `internal/api` by `tygo` (`make gen`).
- The look is ported from T3 Code.
