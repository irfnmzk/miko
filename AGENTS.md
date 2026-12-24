# miko

How to work in this repository: workflow, stack, layout and hard rules.

miko runs AI teammates on your own machines. One Go binary, `miko`, is the **workspace**: it owns all state, runs the bots on coding-agent CLIs (kiro-cli first), and serves the web UI. The same binary runs on a laptop, on a server reached over SSH, or in a Docker container.

miko is bots only. Two things live in a workspace:

- **Bot**: a persistent teammate with memory, routines, tasks and its own desktop on a **computer**: a container with its own CPU and memory on a **machine** (a host miko drives over SSH) or a standalone one that dials in. A bot starts without one and asks for one when it needs a shell; all its commands and files live there (`/home/miko/bots/<id>/home/`). kiro runs on the host; miko carries out the bot's file and shell requests inside the computer. The bot installs its own tools, keeps its own clones there and pushes from them. It owns its soul, job, memory and skills and changes them on its own; every change is kept in a git history in its home.
- **Group**: a chat with several bots. Each bot stays one mind: its group work runs in its own chat's kiro session.

The code calls every chat a **session**: bot chats, group chats and routine runs share one session engine (`internal/session`).

miko may be running while you work on it: the developer's live miko, and agents started from it, can be using this machine right now, so a mistake here can break the tool in use.

## How we work

1. **Plan first, then wait for approval.** Post the plan; run nothing until the developer says "go". "Don't run it yet" means no commands at all.
2. **Commit only when asked**, and only after `make check` and `make test` pass. Run `make test-race` before opening a pull request.
3. **Commit subjects** are `type: short subject`: 50 characters at most, lowercase start, no period. Types: `feat`, `fix`, `perf`, `refactor`, `docs`, `chore`, `test`, `ci`.
4. **Pull requests** are squash merged, so the title is the commit. One request is one pull request.
5. **No AI watermark** on commits, pull requests or tags: no `Co-Authored-By`, no "Generated with", no robot emoji. This overrides any tool default.
6. **Ask before** adding a dependency (each approved one gets a line in [decisions.md](docs/decisions.md)), spending model credits, or touching servers.
7. **No OpenSpec, no committed plans.** Plans live in the issue. A merged pull request is the record.

## Stack

| Part | Choice |
|---|---|
| Workspace | Go, one static binary, `CGO_ENABLED=0` |
| State | SQLite through `modernc.org/sqlite`, SQL migrations embedded in the binary |
| Transport | `net/http`, WebSocket through `github.com/coder/websocket` |
| Agent CLIs | Our own ACP client (JSON-RPC over stdio) in `internal/acp` |
| Bot tools | MCP server through `github.com/modelcontextprotocol/go-sdk` |
| Bots' computers | Containers on machines, driven only through the `docker` command (`--container podman` allowed) locally or over SSH, or standalone containers that dial in; one image, pulled from `ghcr.io/irfnmzk/miko-computer`, never built by miko. On the desktop, the user's own PC with no container |
| Browser | Headed Chromium per bot inside the computer (own Xvnc display, fluxbox with a taskbar, own profile, CDP on container loopback), driven by `agent-browser` through the `browser` command; live view through websockify in the computer and noVNC (`@novnc/novnc`) in the web UI |
| Web UI | The T3 Code stack: React 19, Vite (Vite+ `vp` for lint, format and tests), TypeScript, Tailwind 4, Base UI, TanStack Router, Zustand, `@pierre/diffs`, lucide-react |
| Wire types | Go structs in `internal/api`, generated to TypeScript with `tygo` |
| Desktop | Wails v3 (`purego` backend, no CGO) running the workspace and its window in one process; no background mode |
| Phone app | Expo / React Native in `mobile/` (Android first): its own native UI on the same API, uniwind for Tailwind classes, parts ported from T3 Code's mobile app; shares `web/src/api` and plain logic from `web/src/features` through `~/`; reaches the desktop over the home network or Tailscale |
| Tasks | `make` |

**No Node or Python at runtime.** Node and pnpm are build tools for `web/`; the built UI is embedded in the Go binary.

[T3 Code](https://github.com/pingdotgg/t3code) (MIT) is the reference for UI and the SSH runtime. Read how it solves a problem before inventing one; porting its code is fine. Never use its name, logo or branding in miko.

**UI comes from T3 Code.** Before building a screen, find T3's version and port its markup, Tailwind classes, theme tokens (`apps/web/src/index.css`) and `components/ui` parts. While porting, drop comments, `gt-react` and Effect, and rename files to our style. New visual design needs the developer's approval.

## Commands

| Command | What it does |
|---|---|
| `make dev` | Workspace on `127.0.0.1:7420` with `MIKO_HOME=./.dev`, Vite dev server proxying `/api` and `/ws`. `MIKO_ALLOW_HOST=<name> make dev` also answers that host, for `tailscale serve` |
| `make check` | `gofmt`, `go vet`, `staticcheck`, comment check, type scale check, `tygo` drift, `vp check` (format, lint, types). Run after every change |
| `make test` | Go tests and web tests, without the race detector. No test spends model credits |
| `make test-race` | Go tests with the race detector; slower, run it before opening a pull request |
| `make gen` | Regenerates `web/src/api/` from `internal/api` and the computer image tag |
| `make catalog` | Downloads the provider and model catalog and logos from models.dev into `internal/catalog/catalog.json` and `web/public/logos/`; run it when providers change, then commit the result |
| `make computer-image` | Builds the computer image locally as `miko-computer:dev`; run `MIKO_COMPUTER_IMAGE=miko-computer:dev make dev` to use it. miko itself never builds the image |
| `make computer-image-publish` | Builds the computer image for amd64 and pushes it to ghcr.io when its tag is not published yet; CI runs it on every push to `main` and before a release, while local use still needs `docker login ghcr.io` |
| `make build` | Builds the web UI, embeds it, builds `bin/miko` |
| `make mobile-install` | Installs the phone app's packages (`mobile/`); `make check` and `make test` need them |
| `make mobile-apk` | Runs `expo prebuild` and builds `bin/miko-android.apk` (arm64, JavaScript bundled in). Locally it runs inside a systemd scope capped at 6 GB and 2 CPUs with two Gradle workers; in CI (`CI` set) it runs at full speed with the Gradle build cache. Needs JDK 21 (`JAVA_HOME`) and the Android SDK (`ANDROID_HOME`). With `MIKO_ANDROID_KEYSTORE_FILE` (and the password, alias and key password variables) it signs with the release key; with `MIKO_APP_VERSION` it sets the version. Never run it locally without the cap: an uncapped build can freeze the machine |
| `make mobile-dev-apk` | Builds the development app `bin/miko-android-dev.apk` (Expo dev client, same caps as `mobile-apk`), named miko dev with package `io.github.irfnmzk.miko.dev` so it installs beside the release app; install it once and rebuild only when native code or packages change |
| `make mobile-dev` | Points the phone's port 8081 at this PC over adb and starts Metro, so the development app loads the JavaScript live; changes show in seconds |
| `make desktop` | Builds the web UI and `bin/miko-desktop` (workspace and window in one process) |
| `make desktop-dev` | Runs the desktop app on `./.dev` |
| `make release` | Builds the web UI, `miko` for linux amd64, the desktop app, its `.deb`, `.rpm` and Windows setup into `bin/release/` with checksums; needs `makensis` (package `nsis`). Pushing a `v*` tag runs it in CI and publishes the release and image |
| `make package-repository` | Builds the signed apt/dnf repository from `bin/release/` into `bin/package-repository/`; needs `apt-ftparchive`, `createrepo_c`, `gpg` and `MIKO_SIGNING_KEY_FILE`. The release workflow publishes it to GitHub Pages |
| `make miko-image` | Builds the release and the miko image locally as `miko:dev` |

## Repository map

| Folder | Holds |
|---|---|
| `cmd/miko/` | Headless `main`: flags only |
| `cmd/miko-desktop/` | Desktop `main`: flags only (build tag `desktop`) |
| `internal/workspace/` | Wires every package into a running workspace: start and stop |
| `internal/desktop/` | The desktop window, quit handling and saved port |
| `internal/server/` | HTTP, WebSocket, pairing and auth, and who may use each route |
| `internal/member/` | Workspace members, roles, limits and the signed-in member in a request's context |
| `internal/access/` | Which members see each live event |
| `internal/api/` | Wire types, the source for `tygo` |
| `internal/store/` | SQLite access and `migrations/` |
| `internal/session/` | The session engine for bot chats, group chats and routine runs: turns, items, cards, compaction |
| `internal/bot/` | Bots, memory, tasks and the bot's tools |
| `internal/group/` | Group chats: routing, catch-up and group tools |
| `internal/routine/` | Schedules and triggers |
| `internal/harness/` | Harness interface and capability flags; `kiro/` holds everything Kiro-specific, `claude/`, `codex/` and `antigravity/` everything specific to those CLIs, `hostcli/` what they share, `miko/` miko's own agent loop, `machinetools/` the computer tools miko serves to harnesses |
| `internal/acp/` | ACP client, independent of any CLI |
| `internal/mcp/` | MCP server that serves the bot's tools |
| `internal/processtree/` | Starting a process in its own group and killing the whole tree |
| `internal/files/` | Opening files inside a folder without leaving it |
| `internal/computer/` | One computer (a container): image (`image/`: Dockerfile and scripts), pull, start, caps, files, commands, idle stop, per-bot desktops and the screen gateway |
| `internal/fleet/` | Machines and computers: which computer each bot uses, moves, computer requests and standalone computers joining |
| `internal/tailnet/` | Reading the PC's Tailscale state: installed, signed in, MagicDNS name and address |
| `internal/sharing/` | Phone access: the desktop's extra listener on its home-network or tailnet address |
| `internal/agent/` | The agent inside a standalone computer's image (`cmd/miko-computer-agent`): joins miko and serves SSH over a WebSocket |
| `web/` | React app: routes in `src/routes/`, features in `src/features/<feature>/`, shared UI in `src/components/ui/`, generated types in `src/api/` |
| `mobile/` | The phone app: screens and data in `src/<feature>/`, shared UI parts in `src/ui/`, its own native views (Kotlin, Compose) in `modules/`, config plugins in `plugins/`; `android/` is generated by `expo prebuild` and not committed |
| `tools/` | Our checks, such as the comment check |
| `deploy/` | The miko image (`Dockerfile`) and `compose.yaml` for running miko on a server, the install scripts, the desktop's Linux packages (`linux/`, nfpm) and Windows setup (`windows/`, NSIS) |
| `docs/` | How the code works now, and decisions |

## Hard rules

- **Readable code first.** Code is read far more than it is written; when a shorter version is harder to read, write the longer one.
- **No comments.** Not in Go, TypeScript, CSS or SQL. Say it with names, smaller functions and test names. Only compiler directives stay (`//go:build`, `//go:embed`). Lint suppressions are comments too: fix the code instead, or change the lint config and record why in [decisions.md](docs/decisions.md). `make check` enforces this.
- **Names** are full words (`session`, not `sess`; `request`, not `req`). Common acronyms stay (`id`, `url`, `http`, `acp`, `cdp`). Files are lowercase with dashes in `web/`, lowercase with underscores in Go.
- **Small and flat.** A function does one thing and fits on a screen; return early instead of nesting deeper than three levels. A file holds one idea.
- **Plain over clever.** No generics, interfaces or reflection until a second real implementation needs them; the harness interface is the planned exception.
- **Go:** no package-level mutable state; dependencies are passed in. Errors are wrapped with what failed: `fmt.Errorf("start xvnc: %w", err)`. Every spawned process gets a context, a timeout and its whole process tree killed on stop.
- **Web:** components only render, one per file; logic lives in hooks and plain functions next to them. No `any`. No barrel files. Type uses the scale only: `text-title` for page and dialog titles, `text-heading` for panel and section headings, `text-subheading` for small headings, `text-label` for field and group labels, `text-chat` for chat text, `text-sm` for body and row names, `text-xs` for secondary lines. Server data goes through `src/api/client.ts`, the generated types and the Zustand store, which WebSocket events keep current.
- **Kiro stays in `internal/harness/kiro/`.** Other packages ask the harness for capabilities, never for a CLI by name.
- **Bots reach only their own things.** A bot reads and writes its own chat, the groups it belongs to and its own folder on the computer, and nothing else. It works only in its own clones there. The exception is a PC computer, which is the user's own machine: a bot there can reach what the user can, so only that user's bots may use it and risky commands wait for their approval.
- **Safe by default.** Listen on loopback only; the one exception is the desktop's Phone access, off until the user turns it on and bound only to the one address the user chose: the PC's home-network address or its tailnet address. Tokens never go in URLs or logs. Approvals are on.
- **Tests follow behavior,** sit next to the code, are named as sentences, and fake only what is outside the process: a fake harness or a recorded ACP transcript instead of a real CLI.

## The three ways to break the live miko

1. **Killing by pattern.** Never `pkill -f` or kill a PID found by name or path. Your own agent runs under miko. Kill only a PID you started.
2. **Writing to the live install.** `~/.miko` is the developer's real workspace. Read and copy from it; never start a server against it, migrate it or clean it. Dev uses `MIKO_HOME=./.dev`.
3. **Replacing the live install.** Never build into or replace a running miko binary or an installed desktop app. Changes reach the live miko only through a release: `docker compose pull` on a server, and the Update button or system updates on the desktop.

## Docs

1. `docs/architecture.md` is the map; `docs/decisions.md` records each decision with its date and reason.
2. Docs say what the code does now. Plans and ideas go in issues.
3. When code changes behavior, its doc changes in the same commit. Do not document what the code already shows.
