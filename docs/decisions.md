# Decisions

One line per decision: date, what, why. Newest first. When a decision changes, rewrite its line.

| Date | Decision | Why |
|---|---|---|
| 2026-12-13 | `harness.Machine` is an interface (ensure, read, write, start a command) though only the computer implements it | It is part of the harness boundary, like `Harness`, and every later harness routes its tools through it; tests fake the container behind it |
| 2026-12-13 | The computer image is published to ghcr.io by a GitHub workflow and pulled on first use; miko never builds it | Faster first start than building locally, and the same image everywhere |
| 2026-12-13 | Bots created before the computer start fresh there: their old host folders are ignored | Personal use only; chat history stays, only MEMORY.md and page files are left behind |
| 2026-12-13 | kiro runs on the host, outside the computer, with its native tools. miko advertises ACP `fs` and `terminal` client capabilities and runs every Read/Write/Replace/Run Command inside the bot's desktop (`podman exec`, host path mapped to the bot folder). Browser, screen and takeover are extra miko MCP tools. Other harnesses come later and must route the same way | Tested with kiro-cli 3.10.2 v3: all file and shell calls, sub-agents included, arrived as `fs/*` and `terminal/*` and ran in the container; host untouched. Keeps kiro's tuned tools, the Kiro token stays on the host, one kiro install |
| 2026-12-13 | One shared computer with one desktop per bot (own Xvnc display and Chrome per active bot, lazy start, closed after 30 min idle); one Chrome profile per bot | Each bot gets a clean screen to watch and take over, and all bots work at once; Chrome locks a profile to one process, so profiles cannot be shared across desktops |
| 2026-12-13 | Bots code inside the computer like any other work: own clones there, git and toolchains installed by the bot itself. No special push path. When a tool needs a login, the bot tells the user what to do: device-code logins (`gh auth login --web`, `kiro`-style codes) are relayed in chat, password or 2FA logins go through request_takeover. Tokens live in the computer | Same rule for every tool; no extra miko code for git; the user accepts that tokens sit in the box |
| 2026-12-13 | Bot computer is always a container, driven only through the `docker` command (setting allows `podman`): Docker Desktop on Windows and macOS, Docker Engine or Podman on Linux. kiro stays on the host on every OS (native kiro-cli on Windows 11). Bot files live in a Docker volume, not a host folder. No host Xvnc or plain Chrome window fallback | One code path everywhere; Windows desktop app works through Docker Desktop, which brings WSL2 itself; bind mounts from Windows are slow |
| 2026-12-13 | Headed Chrome driven over CDP | Headless is flagged as automation |
| 2026-12-13 | Captchas, passwords and 2FA: the bot calls request_takeover, a card and the needs-you dot appear, the user takes control in the live view (noVNC, or the real window on Windows/macOS) and presses I'm done or Skip; 30 min timeout; typed values never reach the model. Saved logins later via fill_secret from an encrypted vault, filled by miko on the matching domain only | Same as Rakazo and OpenBot; no captcha solving services |
| 2026-12-13 | Pages use a text directive, as Orca does, not a tool: placement inline, works with any harness | The page shows exactly where the bot puts the line; any harness that writes text and files can do it |
| 2026-12-13 | Bots: no approvals. The bot changes its job (and later routines, memory, skills) silently through miko tools, never files; history and Restore live in Details. Later, only money and outbound or destructive actions will ask | Approval cards made the bot feel like a form; Rakazo and OpenBot both let the bot change itself and keep history. Replaces the earlier job-approval decision |
| 2026-12-13 | Routines will be fully silent too: no chat line when the bot creates, changes or deletes one; the user pauses, edits or deletes them in Details | Same rule as jobs and memory; one less kind of chat noise |
| 2026-12-13 | Bot chats hide the bot's work (tools, thinking, memory); an optional "Show bot activity" setting shows one collapsed line per turn; the sidebar row is picture and name only | Grok-style clean interface, as Rakazo does by default |
| 2026-12-13 | miko gives kiro its own tools through a loopback MCP server with a per-bot token; kiro keeps its native tools | Same pattern as OpenBot and Rakazo; verified that kiro calls injected HTTP MCP tools |
| 2026-12-13 | Bot UI follows Grok Bot: name and picture to create, job set in chat, Details for the rest | Clean and simple; new visual design approved by the developer |
| 2026-12-13 | File previews match T3 Code: images, HTML, markdown, PDF, tables, SQLite, office, epub, fonts, media, notebooks, with T3's preview dependencies | Full parity with T3's file panel was requested |
| 2026-12-13 | Host allowlist and same-origin check on every state-changing request | The API has no auth; without it any web page could drive the agent |
| 2026-12-13 | Model picker and Kiro model/agent/effort handling follow T3 Code's `provider-kiro` | One proven design; ready for more harnesses (Claude Code, Codex) behind the same catalog |
| 2026-12-13 | Composer uses Tiptap, as T3 Code does | Rich input with mentions, slash commands and pasted images |
| 2026-12-13 | Terminal PTY via `charmbracelet/x/xpty` (creack/pty on Unix, ConPTY on Windows) | `creack/pty` alone has no Windows support; `xpty` wraps it and adds ConPTY, maintained by Charm |
| 2026-12-13 | Terminal rendering uses T3's vendored libghostty-vt WebAssembly build | Same terminal look as T3 without an npm dependency |
| 2026-12-13 | Dependency: web `@pierre/trees` 1.0.0, the version T3 Code pins | Renders the files panel tree the way T3 does: lazy folders, search filtering, file icons and changed-file marks |
| 2026-12-13 | Dependency: web `@pierre/diffs` 1.7.0-beta.4, the version T3 Code pins | Renders the diff panel the way T3 does: parsed git patches, virtualized files, syntax highlighting in workers |
| 2026-12-13 | Agents run with full access: miko approves every permission request, no approval UI | Approving each action is too slow; the developer reviews the work log and diffs instead |
| 2026-12-13 | Transcript is a list of items (message, thought, tool call, plan, notice, error) | Tool calls must show between the text in the order they happened |
| 2026-12-13 | One miko per home, enforced by a lock file | A second process would mark the first one's running turns as interrupted |
| 2026-12-13 | Lint: `react/react-in-jsx-scope` off; dev dependencies `@oxlint/plugins` (comment rule) and `@types/node` (Vite config) | The rule is wrong for the `react-jsx` runtime; the plugin and types are needed for `vp check` |
| 2026-12-13 | Dependencies: Go `modernc.org/sqlite`, `github.com/coder/websocket`; Go tools `staticcheck`, `tygo` (pinned with `go get -tool`); web `react`, `@base-ui/react`, `@tanstack/react-router`, `zustand`, `class-variance-authority`, `tailwind-merge`, `lucide-react`, `@fontsource-variable/inter`, `tailwindcss`, `vite-plus` | Same stack as T3 Code; approved for slice 1 |
| 2026-12-13 | miko keeps its own transcript in SQLite and resumes the agent's session with ACP `session/load` | History works without the agent running and the same for every harness |
| 2026-12-13 | UI is ported from T3 Code (theme tokens, `components/ui`, chat markup); no new visual design without approval | No design iteration; internal use, MIT code, no T3 branding |
| 2026-12-12 | Comments are banned in all code; only compiler directives stay | Readable names and small functions carry the meaning; comments drift |
| 2026-12-12 | `make` for tasks | Already on every Linux and macOS host; no extra tool |
| 2026-12-12 | No OpenSpec; plans live in issues and miko sessions | Fewer artifacts to keep in sync |
| 2026-12-12 | No AI watermark on commits, pull requests or tags | Developer preference |
| 2026-12-12 | Web UI uses the T3 Code stack (React, Vite+, Tailwind 4, Base UI, TanStack, Zustand, `@pierre/diffs`) | Reuse T3 Code components and patterns; agents write React well |
| 2026-12-12 | Build miko in Go from scratch instead of forking T3 Code | T3 needs Node and Electron at runtime and is shaped for coding threads, not bots |
| 2026-12-12 | Sessions are user-driven worktree threads; bots cannot reach them | The developer does not trust bots to manage sessions |
| 2026-12-12 | kiro-cli over ACP is the first harness; Claude Code and Codex later | Kiro credits available; Kiro allows custom ACP clients |
| 2026-12-12 | One Go binary owns state, no Node or Python at runtime | Lightweight; runs the same on a laptop, over SSH and in Docker |
