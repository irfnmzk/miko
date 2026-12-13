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
3. The harness turns agent updates into `harness.Event`s: text, thoughts, tool calls and plans.
4. The service saves each one as an item, in order, and publishes `item.added`, `item.updated` and `item.delta` to every browser through the WebSocket hub.
5. `GET /api/sessions/{id}/diff?scope=uncommitted|branch` returns a unified git patch of the session folder, untracked files included. `branch` compares against the merge-base with the session's base branch, or the repository's default branch.
6. `POST /api/sessions/{id}/cancel` stops the turn. Open tool calls are marked failed and a "Stopped." notice is added.

## State

- `MIKO_HOME` (default `~/.miko`, `./.dev` in `make dev`) holds `miko.db`, `kiro.log` and `scratch/<session id>/`.
- miko keeps its own transcript as `items`: messages, thoughts, tool calls, plans, notices and errors. History shows without the agent running and works the same for every harness.
- Text items are saved when they stop streaming; tool calls and plans are saved on every update.
- `sessions.turn_running` is set while a turn runs. On start, miko marks turns it was running when it stopped as "Interrupted" and fails their open tool calls.
- `miko.lock` in the home allows one miko per home, so two processes never share a database.
- Each session stores the agent's own session id. After a restart, the next message resumes it with ACP `session/load`; the replayed history is not streamed to the UI.

## Agent process

- One `kiro-cli acp --agent-engine v3` process serves every session. It starts on first use and restarts on the next call if it died.
- It runs in its own process group; stopping miko stops the whole group.
- Every permission request is approved (`allow_always`, else `allow_once`). miko runs agents with full access; there are no approvals in the UI.

## Web UI

- `web/` is a Vite+ React app. `make build` embeds `web/dist` into the binary; `make dev` runs Vite with `/api` and `/ws` proxied to the Go server.
- `web/src/api/types.ts` is generated from `internal/api` by `tygo` (`make gen`).
- The look is ported from T3 Code.
- The diff panel (`web/src/features/diff/`) renders `GET /api/sessions/{id}/diff` with `@pierre/diffs`. It reloads when it opens, when a turn ends and when an edit, delete or move tool call completes. Open/closed and scope are kept per session in `state/diff-panel-store.ts`.
