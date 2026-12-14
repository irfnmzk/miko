# miko

How to work in this repository: workflow, stack, layout and hard rules.

miko runs AI teammates on your own machines. One Go binary, `miko`, is the **workspace**: it owns all state, runs coding-agent CLIs (kiro-cli first), and serves the web UI. The same binary runs on a laptop, on a server reached over SSH, or in a Docker container.

Three things live in a workspace:

- **Project**: a folder the user added. Git is optional; worktrees, diffs and pull requests need it.
- **Session**: a chat with a coding agent, started and driven only by the user. The UI calls this mode **Build** (pages under `/build/`); the code keeps the name session, because bot chats, group chats and routine runs use the same session engine. It runs in one of four places:
  - **scratch**: no project; a fresh folder at `~/.miko/scratch/<id>/`
  - **folder**: directly in the project folder
  - **worktree**: its own branch and worktree at `~/.miko/worktrees/<repo>/<branch>/`
  - **cloud**: a Kiro cloud sandbox on a GitHub or GitLab repository
  The usual flow: issue → worktree or cloud session → iterate → pull request merged → clean up.
- **Bot**: a persistent teammate with memory, routines and its own desktop on the bots' **computer**: one Docker container per workspace, where all its commands and files live (`/home/miko/bots/<id>/home/`). kiro runs on the host; miko carries out the bot's file and shell requests inside the computer. The bot installs its own tools, keeps its own clones there and pushes from them. It never edits its own instructions or config without the user's approval.

Sessions come first; bots are built after the session loop works.

miko builds itself. Once the session loop works, all work on miko happens inside miko, so a mistake here can break the tool the developer is using right now.

## How we work

1. **Plan first, then wait for approval.** Post the plan; run nothing until the developer says "go". "Don't run it yet" means no commands at all.
2. **Commit only when asked**, and only after `make check` and `make test` pass.
3. **Commit subjects** are `type: short subject`: 50 characters at most, lowercase start, no period. Types: `feat`, `fix`, `perf`, `refactor`, `docs`, `chore`, `test`, `ci`.
4. **Pull requests** are squash merged, so the title is the commit. One request is one pull request.
5. **No AI watermark** on commits, pull requests or tags: no `Co-Authored-By`, no "Generated with", no robot emoji. This overrides any tool default.
6. **Ask before** adding a dependency (each approved one gets a line in [decisions.md](docs/decisions.md)), spending model credits, or touching servers.
7. **No OpenSpec, no committed plans.** Plans live in the issue or the miko session. A merged pull request is the record.

## Stack

| Part | Choice |
|---|---|
| Workspace | Go, one static binary, `CGO_ENABLED=0` |
| State | SQLite through `modernc.org/sqlite`, SQL migrations embedded in the binary |
| Transport | `net/http`, WebSocket through `github.com/coder/websocket` |
| Agent CLIs | Our own ACP client (JSON-RPC over stdio) in `internal/acp` |
| Bot tools | MCP server through `github.com/modelcontextprotocol/go-sdk` |
| Bots' computer | One container per workspace, driven only through the `docker` command (`--container podman` allowed); image built locally from `internal/computer/Dockerfile`, embedded in the binary |
| Browser | Headed Chromium per bot inside the computer (own Xvnc display, fluxbox with a taskbar, own profile, CDP on container loopback), driven by `agent-browser` through the `browser` command; live view through websockify in the computer and noVNC (`@novnc/novnc`) in the web UI |
| Terminal | `github.com/creack/pty` |
| Web UI | The T3 Code stack: React 19, Vite (Vite+ `vp` for lint, format and tests), TypeScript, Tailwind 4, Base UI, TanStack Router, Zustand, `@pierre/diffs`, xterm.js, lucide-react |
| Wire types | Go structs in `internal/api`, generated to TypeScript with `tygo` |
| Desktop | Wails v3 (`purego` backend, no CGO) running the workspace and its window in one process; no background mode |
| Tasks | `make` |

**No Node or Python at runtime.** Node and pnpm are build tools for `web/`; the built UI is embedded in the Go binary.

[T3 Code](https://github.com/pingdotgg/t3code) (MIT) is the reference for UI, sessions, worktrees and the SSH runtime. Read how it solves a problem before inventing one; porting its code is fine. Never use its name, logo or branding in miko.

**UI comes from T3 Code.** Before building a screen, find T3's version and port its markup, Tailwind classes, theme tokens (`apps/web/src/index.css`) and `components/ui` parts. While porting, drop comments, `gt-react` and Effect, and rename files to our style. New visual design needs the developer's approval.

## Commands

| Command | What it does |
|---|---|
| `make dev` | Workspace on `127.0.0.1:7420` with `MIKO_HOME=./.dev`, Vite dev server proxying `/api` and `/ws`. `MIKO_ALLOW_HOST=<name> make dev` also answers that host, for `tailscale serve` |
| `make check` | `gofmt`, `go vet`, `staticcheck`, comment check, `tygo` drift, `vp check` (format, lint, types). Run after every change |
| `make test` | Go tests and web tests. No test spends model credits |
| `make gen` | Regenerates `web/src/api/` from `internal/api` |
| `make build` | Builds the web UI, embeds it, builds `bin/miko` |
| `make desktop` | Builds the web UI and `bin/miko-desktop` (workspace and window in one process) |
| `make desktop-dev` | Runs the desktop app on `./.dev` |

## Repository map

| Folder | Holds |
|---|---|
| `cmd/miko/` | Headless `main`: flags only |
| `cmd/miko-desktop/` | Desktop `main`: flags only (build tag `desktop`) |
| `internal/workspace/` | Wires every package into a running workspace: start and stop |
| `internal/desktop/` | The desktop window, quit handling and saved port |
| `internal/server/` | HTTP, WebSocket, pairing and auth |
| `internal/api/` | Wire types, the source for `tygo` |
| `internal/store/` | SQLite access and `migrations/` |
| `internal/session/` | Worktree sessions: create, run, diff, clean up |
| `internal/git/` | `git` and `gh` commands |
| `internal/bot/` | Bots, memory, bot clones |
| `internal/routine/` | Schedules and triggers |
| `internal/harness/` | Harness interface and capability flags; `kiro/` holds everything Kiro-specific |
| `internal/acp/` | ACP client, independent of any CLI |
| `internal/tools/` | MCP server with the bot's tools |
| `internal/computer/` | The bots' container: image (`image/`: Dockerfile and scripts), start, files, commands, per-bot desktops and the screen gateway |
| `internal/terminal/` | PTY sessions |
| `internal/selfupdate/` | Build from `main`, swap binary, health check, rollback |
| `web/` | React app: routes in `src/routes/`, features in `src/features/<feature>/`, shared UI in `src/components/ui/`, generated types in `src/api/` |
| `tools/` | Our checks, such as the comment check |
| `docs/` | How the code works now, and decisions |

## Hard rules

- **Readable code first.** Code is read far more than it is written; when a shorter version is harder to read, write the longer one.
- **No comments.** Not in Go, TypeScript, CSS or SQL. Say it with names, smaller functions and test names. Only compiler directives stay (`//go:build`, `//go:embed`). Lint suppressions are comments too: fix the code instead, or change the lint config and record why in [decisions.md](docs/decisions.md). `make check` enforces this.
- **Names** are full words (`session`, not `sess`; `request`, not `req`). Common acronyms stay (`id`, `url`, `http`, `acp`, `cdp`). Files are lowercase with dashes in `web/`, lowercase with underscores in Go.
- **Small and flat.** A function does one thing and fits on a screen; return early instead of nesting deeper than three levels. A file holds one idea.
- **Plain over clever.** No generics, interfaces or reflection until a second real implementation needs them; the harness interface is the planned exception.
- **Go:** no package-level mutable state; dependencies are passed in. Errors are wrapped with what failed: `fmt.Errorf("start xvnc: %w", err)`. Every spawned process gets a context, a timeout and its whole process tree killed on stop.
- **Web:** components only render, one per file; logic lives in hooks and plain functions next to them. No `any`. No barrel files. Server data goes through `src/api/client.ts`, the generated types and the Zustand store, which WebSocket events keep current.
- **Kiro stays in `internal/harness/kiro/`.** Other packages ask the harness for capabilities, never for a CLI by name.
- **Bots never touch sessions.** The bot's MCP server has no tool to create, read, prompt or close a session. A bot works only in its own clones on the computer.
- **Safe by default.** Listen on loopback only. Tokens never go in URLs or logs. Approvals are on.
- **Tests follow behavior,** sit next to the code, are named as sentences, and fake only what is outside the process: a fake harness or a recorded ACP transcript instead of a real CLI.

## The three ways to break the live miko

1. **Killing by pattern.** Never `pkill -f` or kill a PID found by name or path. Your own agent runs under miko. Kill only a PID you started.
2. **Writing to the live install.** `~/.miko` is the developer's real workspace. Read and copy from it; never start a server against it, migrate it or clean it. Dev uses `MIKO_HOME=./.dev`.
3. **Bypassing self-update.** Never build into or replace the running binary or `~/.miko/self/`. Changes reach the live miko only through a merged pull request and the update button.

## Docs

1. `docs/architecture.md` is the map; `docs/decisions.md` records each decision with its date and reason.
2. Docs say what the code does now. Plans and ideas go in issues.
3. When code changes behavior, its doc changes in the same commit. Do not document what the code already shows.
