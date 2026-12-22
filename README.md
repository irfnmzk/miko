<p align="center">
  <img src="docs/images/banner.png" alt="miko: AI teammates that work on your own machines" width="100%">
</p>

<p align="center">
  <a href="https://github.com/irfnmzk/miko/releases/latest"><img src="https://img.shields.io/github/v/release/irfnmzk/miko?label=release" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/irfnmzk/miko" alt="MIT license"></a>
</p>

<p align="center">
  <a href="#install"><b>Download for Windows or Linux</b></a> ·
  <a href="#run-it-on-a-server">Run it on a server</a> ·
  <a href="#for-developers">For developers</a>
</p>

miko lets you build a small team of AI helpers. Each helper, called a bot, has a name, a job and a memory. You talk to each one in its own chat, the way you'd message a coworker. A bot can browse the web, write documents, work on code and do things on a schedule. When something matters, it asks you first.

Everything stays with you. Your chats, files and passwords live on your own computer or your own server, not in someone else's cloud.

## What a bot can do

### Hand you finished work

Tell a bot what you need in plain words. It replies like a person would and can hand you a finished page, such as a plan, a report or a chart, right in the chat. Bigger jobs go on its task list, so you can see what it's working on, what's ready and what's waiting for you.

![A bot planning a week of posts as a page, with its task list beside it](docs/images/chat.png)

### Use its own computer and browser

A bot can get its own small computer with a web browser. Watch it work from the side panel, open its screen full size, or take over the mouse and keyboard when it gets stuck on something like a captcha. In the desktop app, a bot can work on your own PC instead.

![A bot's computer, opened full size, searching a map for cafés](docs/images/browser.png)

### Ask before it acts

Nothing important happens behind your back. Before a bot sends an email, pays for something or deletes what can't be brought back, you get a card in the chat with Allow and Deny.

When a bot needs to log in somewhere, it sends you a secure form. What you type goes straight into miko's locked vault. The bot can use the login, but it can never read the password back, so it can't leak through a chat or a screenshot.

![A bot asking to use Gmail, to save a login and to send an email](docs/images/approvals.png)

### Connect to the apps you already use

Bots plug into services that offer an MCP connection, such as Notion, Linear or Gmail. Ask the bot to connect, approve the card and sign in if the service asks. There's no list to pick from and no keys to copy around.

### Keep going on its own

Ask for something every Monday at 9, or every evening, and the bot sets up a routine for itself. It can also keep an eye on something and tell you when it changes. Longer work runs in a thread next to the chat, so you can keep talking while it works and pick up the result when it's ready.

![A coding task running in a thread, ready for review](docs/images/tasks.png)

### Learn how you like things done

A bot remembers who you are, what you've told it and how you want things done. It writes its own notes and step-by-step skills as it goes, and you can look back at every change.

### Work with your team

Invite the people you work with. Each person gets their own bots, and you decide how much computer power and storage each can use. Share a bot with some or all of your team, and everyone talks to it in the same chat with the same task list.

### Come with you

miko works in any browser, including on your phone, and can send you a notification when a bot needs you. Over HTTPS you can add it to your home screen and it opens like an app.

<p align="center">
  <img src="docs/images/phone.png" alt="miko on a phone: the list of bots and a chat waiting for approval" width="560">
</p>

## Bring your own AI

miko doesn't sell AI. Your bots think with an account you already have:

| You have | How miko uses it |
|---|---|
| A subscription to an AI coding agent | Install its command line tool and sign in once. miko drives it, and your subscription pays for the bots' work. Settings → Harnesses lists the agents miko supports, and more are on the way ([#55](https://github.com/irfnmzk/miko/issues/55)) |
| An API key from OpenRouter, OpenAI, DeepSeek, Google, Mistral or any OpenAI-compatible service | Add it in Settings → Harnesses. miko runs the bot itself and shows what each bot spends |

A subscription always goes through that company's own tool, so miko never holds your sign-in.

## Install

Download the app from the [releases page](https://github.com/irfnmzk/miko/releases/latest). It runs miko in a window, only while it's open.

| System | Download | Install |
|---|---|---|
| Windows 10 or 11 | `miko-setup-windows-amd64.exe` | Open it. Windows may show "Windows protected your PC" the first time, because the app isn't signed yet: choose More info, then Run anyway |
| Debian 12+, Ubuntu 24.04+, Linux Mint 22+ | `miko-desktop_<version>_amd64.deb` | `sudo apt install ./miko-desktop_*_amd64.deb` |
| Fedora | `miko-desktop-<version>.x86_64.rpm` | `sudo dnf install ./miko-desktop-*.x86_64.rpm` |
| openSUSE Tumbleweed | `miko-desktop-<version>.x86_64.rpm` | `sudo zypper install ./miko-desktop-*.x86_64.rpm` |
| Other Linux | `miko-desktop-linux-amd64.tar.gz` | Unpack it and run `miko-desktop`. It needs GTK 4 and WebKitGTK 6.0 |

**Updating:** on Windows and with the tar.gz, the app tells you when a new version is out; open Settings → About and choose Update. The `.deb` and `.rpm` add miko's package repository, so new versions arrive with your system's updates. Uninstall on Windows from Settings → Apps.

miko only listens on your own computer. Nobody else on your network can reach it unless you set that up.

## Run it on a server

Run miko on an always-on machine so bots keep working while your laptop is closed, and open it from any browser.

**With Docker:** copy [`deploy/compose.yaml`](deploy/compose.yaml) to your server, set `MIKO_URL` to the address you'll open it at, then:

```sh
docker compose up -d
docker compose logs miko
```

The log has your sign-in link. To update, run `docker compose pull`, then `docker compose up -d`.

**Without Docker, on Linux:** this installs miko into `~/.local/bin` as a systemd user service. Run it again to update.

```sh
curl -fsSL https://raw.githubusercontent.com/irfnmzk/miko/main/deploy/install.sh | bash
~/.local/bin/miko pair                # prints your sign-in link
loginctl enable-linger $USER          # keep it running after you log out
```

Either way, miko listens on `127.0.0.1:7420`. Put it behind a reverse proxy with HTTPS, or use [`tailscale serve`](https://tailscale.com/kb/1312/serve). With the install script, a server that has Docker or Podman also runs your bots' computers; you can add more machines over SSH from Settings → Computers. On a server where you can't sign in to an agent's command line tool, add its API key in Settings → Harnesses instead.

## How it works

![You talk to miko; miko asks the AI what to do, runs each step on the bot's computer and connects to your apps](docs/images/how-it-works.png)

You only ever talk to miko. miko asks the AI what to do next, then carries out each step itself on the bot's computer, so the AI never touches your machines directly. That's why miko can stop and ask you first, and why the vault can give a bot a login without showing it the password.

miko is one program that holds your workspace: bots, chats, tasks and the vault, in one SQLite file. The web app is built into it, so there's nothing else to run.

Each bot's computer is a small container with its own share of CPU and memory, on the miko machine or on other machines you add. A bot's files are backed up to miko regularly, so if a computer is deleted or a machine dies, the bot picks up its work on another one. In the desktop app, bots can use your own PC instead, and anything risky waits for your approval.

## For developers

miko is written in Go with a React web app built into the same binary. [`AGENTS.md`](AGENTS.md) explains how to work on it, [`docs/architecture.md`](docs/architecture.md) describes how each part works, and [`docs/decisions.md`](docs/decisions.md) lists the choices made along the way and why.

```sh
make dev    # a development copy at http://127.0.0.1:7420
make check  # format, lint and type checks
make test   # Go and web tests
```

Questions, bugs and ideas go in [issues](https://github.com/irfnmzk/miko/issues).

## License

[MIT](LICENSE)
