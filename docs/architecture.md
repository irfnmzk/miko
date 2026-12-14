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
6. `/api/sessions/{id}/files`, `/file` (GET and PUT) and `/file-index` browse and edit the session folder. Paths cannot leave the folder, even through symlinks. A save carries the revision it started from; if the file changed since, the server answers 409 with the current file instead of overwriting.
7. `POST /api/sessions/{id}/terminals` opens a shell in the session folder on a pseudo-terminal (`internal/terminal`, via `charmbracelet/x/xpty`). `GET /api/terminals/{id}/stream` is a WebSocket: binary frames carry output and keystrokes, text frames carry `resize` and `exit`. Reattaching replays the last 512KB. Closing a terminal hangs up its shell, then kills every process in its session; miko closes all terminals when it stops.
8. `GET /api/harnesses` lists each harness's catalog: models, per-model options (reasoning effort, agent) and slash commands. Kiro's models come from `kiro-cli chat --list-models --format json`, its agents from ACP `_kiro/config/template`, and effort levels from a built-in table, as T3 Code does. A session stores its harness, model and options; before every prompt the harness applies them with ACP `session/set_config_option` (agent, then model, then effort). The harness is fixed after the first message; the model is not.
9. Image attachments are saved to `MIKO_HOME/attachments/<id>`, listed on the user message, served from `GET /api/attachments/{id}`, and sent to the agent as ACP image blocks.
10. `POST /api/sessions/{id}/commands` runs a harness command; kiro's `/compact` uses `_kiro/session/compact`.
11. `GET /api/sessions/{id}/raw/<path>` serves a workspace file for previews, with `Content-Security-Policy: sandbox`, so an HTML page runs with an opaque origin even when opened directly; its relative CSS, scripts and images load from the files beside it. With `?theme=dark|light`, an `.html`/`.htm` file gets a `<style>` at the start of its `<head>` that sets miko's palette for that theme (`--background`, `--foreground`, `--card`, `--muted`, `--muted-foreground`, `--border`, `--primary`, `--radius`, `--font-sans`, `--font-mono`, `--chart-1`…`--chart-5`, `color-scheme`); without it the file is served unchanged.
12. `POST /api/sessions/{id}/cancel` stops the turn.

## Bots

- A bot (`internal/bot`) is a row in `bots` plus a working folder on the computer, `/home/miko/bots/<id>/home/` (holding `MEMORY.md` and its pages). The host keeps an empty `MIKO_HOME/bots/<id>/home/` as kiro's working directory. Its chat is a session row linked by `sessions.bot_id`, so it reuses turns, items, streaming and Stop; bot chats are not listed as sessions.
- miko reads `MEMORY.md` and page files (`/api/sessions/{id}/raw/...`) from the computer, never from the host.
- The job lives only in `bot_jobs` (versioned). The bot sets it through the `set_job` tool, without approval and without anything in the chat; restoring an old version (`POST /api/bots/{id}/jobs/{version}/restore`) adds it as a new version. A restored job is sent to the bot on its next turn; a job the bot set itself is not repeated.
- miko serves its tools to kiro as an MCP server at `POST /mcp` on loopback. Each bot gets a random bearer token, passed in ACP `session/new` and `session/load`; the token decides which bot a call belongs to.
- Session hooks (`session.Hooks`) let the bot package add the tool server, put a `<miko_bot>` block (name, job, memory, time, rules) in front of the first prompt of every kiro session and a short `<miko_turn>` block on later turns. Memory saves leave nothing in the chat.
- The `<miko_bot>` block tells the bot how to show a page: write one self-contained file (under 512 KB, unique name) in its working folder, use the theme variables with fallbacks, never a fixed `100vh`, and put `::miko-page{file="…" title="…"}` on its own line in the reply. It updates the same file when asked to change a page.
- If kiro cannot load a session, a new one is started and the last 30 messages (≤16 KB) go into the `<miko_bot>` block, so the bot continues where it left off.

Every request passes a guard first: the `Host` must be loopback or the `--listen` host (stops DNS rebinding), and any request that changes state must come from miko's own origin (stops other web pages and sandboxed previews from driving the agent). Open tool calls are marked failed and a "Stopped." notice is added.

## Bots' computer

- `internal/computer` runs one container per workspace through the `docker` command (`--container` picks `podman` instead). Name `miko-computer-<first 8 hex of sha256(MIKO_HOME)>`, volume `<name>-home` at `/home/miko`, network `<name>-network`, hostname `miko-computer`, 4 GB memory, 1 GB shared memory, 2048 processes.
- The image is built locally from `internal/computer/image/` (Dockerfile, `miko-computer-init`, `miko-desktop`; Debian, user `miko` with passwordless sudo). The folder is embedded in the binary and sent as a tar to `docker build -`; the tag is `miko-computer:<first 12 hex of a sha256 over every file>`, so any change builds a new image.
- It is created on the first bot turn: build the image if missing, create the network if missing, `docker run --init ... sleep infinity`. The label `miko.spec` holds a hash of the image and every run setting; a stopped container is started, one with another spec is removed and recreated, and the volume is kept.
- Host paths under `MIKO_HOME/bots` map to `/home/miko/bots` (Windows paths too); other absolute paths are taken as paths inside the computer.
- Files: `docker exec cat` and `docker exec -i bash -c 'cat > file'`. Commands: `docker exec setsid --wait bash -c` in the bot's folder; the run's process group id goes to `/tmp/miko-runs/<run id>`, and stopping a command kills that group as root inside the container (killing `docker exec` alone would leave it running). Commands stop after 30 minutes; output keeps the newest 1 MB.
- The container's main process is `miko-computer-init`, which runs websockify on port 6080 with a token file; the port is published on `127.0.0.1` only (`docker port` finds it).
- `miko-desktop ensure <bot> <token>` (under a lock) gives the bot a display number, starts `Xvnc :N` (VNC on container loopback port 5900+N, no password), openbox and Chromium (`--user-data-dir=/home/miko/bots/<bot>/chrome`, CDP on container loopback port 9221+N, `--no-sandbox --test-type`), and writes `<token>: localhost:5900+N` to the gateway's token file. It restarts whatever died and prints the display and CDP port.
- The image also holds `agent-browser` (v0.45.0, checksum pinned) and a `browser` wrapper: it runs `miko-desktop ensure $MIKO_BOT_ID`, waits for that Chrome's CDP port, and runs `agent-browser --cdp <port> --session <bot>`, so a bot always drives its own Chrome on its own screen. miko sets `MIKO_BOT_ID` on every command whose folder is under `/home/miko/bots/<id>/`. The bot's `<miko_bot>` block lists the browser commands.
- `GET /api/bots/{id}/screen` is a WebSocket (subprotocol `binary`, same origin rules as the other sockets). miko asks the bot service for the bot's random screen token (kept in memory), ensures the desktop, dials `ws://127.0.0.1:<port>/websockify?token=…` and relays frames both ways.
- No Docker, or Docker not running, ends the turn with a message telling the user what to install or start.

## State

- `MIKO_HOME` (default `~/.miko`, `./.dev` in `make dev`) holds `miko.db`, `kiro.log` and `scratch/<session id>/`.
- miko keeps its own transcript as `items`: messages, thoughts, tool calls, plans, notices and errors. History shows without the agent running and works the same for every harness.
- Text items are saved when they stop streaming; tool calls and plans are saved on every update.
- `sessions.turn_running` is set while a turn runs. On start, miko marks turns it was running when it stopped as "Interrupted" and fails their open tool calls.
- `miko.lock` in the home allows one miko per home, so two processes never share a database.
- Each session stores the agent's own session id. After a restart, the next message resumes it with ACP `session/load`; the replayed history is not streamed to the UI.

## Agent process

- One `kiro-cli acp --agent-engine v3` process serves every coding session, and a second one serves every bot chat. Each starts on first use and restarts on the next call if it died.
- The bot kiro is given the computer (`harness.Machine`): `initialize` advertises the `fs` and `terminal` client capabilities, so kiro sends its own Read, Write, Replace and Run Command as `fs/read_text_file`, `fs/write_text_file` and `terminal/*` requests, which miko carries out on the computer. `_kiro/terminal/shell_type` is answered `bash`. kiro does not release terminals when a turn is cancelled, so Stop kills every command of that session itself.
- It runs in its own process group; stopping miko stops the whole group.
- Every permission request is approved (`allow_always`, else `allow_once`). miko runs agents with full access; there are no approvals in the UI.

## Web UI

- `web/` is a Vite+ React app. `make build` embeds `web/dist` into the binary; `make dev` runs Vite with `/api` and `/ws` proxied to the Go server.
- `web/src/api/types.ts` is generated from `internal/api` by `tygo` (`make gen`).
- The look is ported from T3 Code.
- The sidebar opens on bots (`web/src/features/bots/`): pinned first, then newest, hidden ones left out, filtered by name. A row shows only the picture (shape, color and initials) and the name, with `···` while it runs; an unseen reply makes the name bold with a blue dot. Unseen means `bot.lastReplyAt` is later than the time recorded in localStorage when the chat was last open. Right-click or the row menu renames, pins, hides or deletes. The footer switches the sidebar to the sessions and projects list; hidden bots are reached from the sidebar menu; Mod+N opens New bot.
- A bot's chat (`/bots/$botId`) is the session chat bound to `bot.sessionId`, without the diff, files and terminal controls. Bot sessions are kept apart from the session list (`botSessions` in `state/sessions-store.ts`); `bot.changed` and `bot.removed` keep `state/bots-store.ts` current. A bot chat shows only messages, errors and "Working…"; tool calls, thoughts, plans and notices appear as the collapsed work-log group only when "Show bot activity" (localStorage, off by default) is on. The Details panel shows the Computer preview, Routines and Pages; its gear opens Settings with the picture and name (editable), the current job, the activity setting and Delete bot. Job versions stay in `bot_jobs` and the restore and memory endpoints remain, but the UI does not show them.
- The Details panel's Computer section shows a live, view-only preview of the bot's screen (noVNC, 16:10, scaled to fit), streaming only while the panel is open. Clicking it opens a full-window view over the app (`features/computer/`): bot picture and name, Take control / Give back control, close. Esc closes it unless you hold control; closing, or leaving the bot's chat, always hands control back. The screen reconnects with backoff up to 10 s.
- Assistant replies render as markdown (`web/src/features/markdown/`): `unified` with `remark-parse`, `remark-gfm`, `remark-math` (`$$…$$` only, so prices stay text), `remark-rehype`, `rehype-raw` and `rehype-sanitize`, then `hast-util-to-jsx-runtime`. Parsed trees are cached by text. Links open in a new tab with `rel="noopener noreferrer"`; math renders with KaTeX, loaded on first use; fenced code is highlighted with the `@pierre/diffs` shared highlighter and the diff themes, plain until it loads. Streaming text is parsed again on every delta.
- Pages (`web/src/features/pages/`): before markdown runs, whole lines matching `::miko-page{file="…" title="…"}` outside code fences (at most 8 per message) are split out and shown as a card at that spot. `file` is relative to the session folder (a bot's home for bot chats); absolute paths, `..` and other types show "Page not found". `.html`/`.htm` render in an iframe (`sandbox="allow-scripts"`, lazy, no referrer) from the raw route with `?theme=`, images as `<img>`, `.md` with the markdown renderer. The card is 480px tall with Expand (a dialog, `state/page-dialog-store.ts`) and Open in new tab. Its URL carries a version from the session's items that changes when a turn ends, so a rewritten page reloads. The bot Details panel lists the chat's pages under Pages, newest first and once per file; clicking one expands it.
- The right panel (`web/src/features/panel/`) holds two tabs, Diff and Files. Open/closed, the active tab and the open file are kept per session in `state/right-panel-store.ts`; Mod+D toggles the Diff tab and Mod+P opens the file picker. The panel and the file tree beside the editor are resized by dragging their left edge; both widths are kept in localStorage.
- The diff panel (`web/src/features/diff/`) renders `GET /api/sessions/{id}/diff` with `@pierre/diffs`. It reloads when it opens, when a turn ends and when an edit, delete or move tool call completes. Scope is kept per session in `state/diff-panel-store.ts`. Clicking a file name in a diff header opens it in the Files tab.
- The files panel (`web/src/features/files/`) shows the session folder as a `@pierre/trees` tree, loading each folder when it opens, and edits the open file with the `@pierre/diffs` editor. Edits save themselves 500 ms after typing stops, with the revision they started from. A 409 shows a notice offering Reload (take the file on disk) or Overwrite (save again over the new revision). Files with uncommitted changes are marked from the uncommitted diff. The open file reloads when a completed tool call touches it and it has no unsaved edits; folders reload when a turn ends. Unsaved drafts live in `state/open-files-store.ts`.
- File paths in tool call details are shown relative to the session folder and open in the Files tab.
- The composer (`web/src/features/composer/`) is a Tiptap editor. It sends its document as markdown: bold, italic, strike, inline code, fenced code blocks with a language, lists and task lists, and `@` file mentions as `[name](session-relative/path)` links. Enter sends, Shift+Enter starts a new line, Enter inside a code block adds a line, and Up/Down at the edges walk the session's earlier prompts. `@` lists files from `/file-index` (sessions only); `/` lists the harness's slash commands once the session has a message. Pasted or dropped images (up to 10, 10 MB each) are sent as attachments and shown above the user message.
- The model picker lists each harness's models with search and shows the selected model's options (Reasoning, Agent) beside the list. A session saves its choice with `PUT /api/sessions/{id}/selection`, a draft keeps it in `state/drafts-store.ts` and sends it on create. The harness is locked after the first message. The last choice is kept in localStorage and new drafts start from it.
- The terminal drawer (`web/src/features/terminal/`) sits under the chat and is toggled with Mod+J or the header button. Opening it on a session without terminals starts one. Each terminal renders with the vendored libghostty-vt WebAssembly build (`web/src/terminal/ghostty/`, with its MIT licenses next to the wasm and the symbols font) and keeps its own stream socket, reconnecting with backoff and replacing the screen with the replayed scrollback. Terminals stay mounted while their tab or drawer is hidden, and the last ten sessions' drawers stay mounted across session switches. Open/closed and the active terminal are kept per session in `state/terminal-store.ts`; the drawer height is kept in localStorage. "Run in terminal" on an execute tool call types the command into the active running terminal, or a new one.
