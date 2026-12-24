<p align="center">
  <img src="docs/images/banner.png" alt="miko: AI teammates that work on your own machines" width="100%">
</p>

<h3 align="center">Your own AI team. Bring your own subscription.</h3>

<p align="center">
  Give each bot a job. Get back finished work. Keep it all on your own machine.
</p>

<p align="center">
  <a href="#on-your-pc"><img src="https://img.shields.io/badge/Download-Windows_%26_Linux-2563eb?style=for-the-badge" alt="Download for Windows or Linux"></a>
  <a href="#on-a-server"><img src="https://img.shields.io/badge/Run_on_a_server-Docker_%26_Linux-334155?style=for-the-badge" alt="Run on a server"></a>
  <a href="#how-it-works"><img src="https://img.shields.io/badge/Docs-How_it_works-334155?style=for-the-badge" alt="Docs"></a>
</p>

<p align="center">
  <a href="https://github.com/irfnmzk/miko/releases/latest"><img src="https://img.shields.io/github/v/release/irfnmzk/miko?label=release" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/irfnmzk/miko" alt="MIT license"></a>
</p>

<p align="center">
  <b>Works with</b>
  <br><br>
  <img src="docs/images/works-with/claude-code.svg" alt="" height="20" align="texttop">&nbsp;Claude Code&emsp;
  <picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/works-with/codex-dark.svg"><img src="docs/images/works-with/codex-light.svg" alt="" height="20" align="texttop"></picture>&nbsp;Codex&emsp;
  <img src="docs/images/works-with/antigravity.png" alt="" height="20" align="texttop">&nbsp;Antigravity&emsp;
  <img src="docs/images/works-with/kiro.svg" alt="" height="20" align="texttop">&nbsp;Kiro&emsp;
  <picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/works-with/api-key-dark.svg"><img src="docs/images/works-with/api-key-light.svg" alt="" height="20" align="texttop"></picture>&nbsp;<i>or any API key</i>
  <br><br>
  <sub>Use the subscription you already have, at no extra cost. miko never holds your login.</sub>
</p>

## Why miko

miko lets you build a small team of AI helpers. Each one, called a bot, has a name, a job, a memory and its own computer. You chat with it like you'd message a coworker.

- **Hands you finished work.** Ask in plain words and get back a plan, a report or a chart, right in the chat.
- **Has its own computer and browser.** Watch it work, or take over the mouse when it gets stuck.
- **Asks before it acts.** Emails, payments and deletes wait for your Allow. Passwords go into a locked vault the bot can use but never read.
- **Connects to your apps.** Notion, Linear, Gmail and any other service with an MCP connection. Just ask.
- **Keeps going on its own.** Routines every Monday at 9, alerts when something changes, long jobs on a task list.
- **Remembers how you like things.** It keeps its own notes and skills, and you can see every change.
- **Works with your team, and on your phone.** Share bots with the people you work with, and get a notification when a bot needs you.

Everything stays with you: chats, files and passwords live on your own computer or your own server, not in someone else's cloud.

<table>
<tr>
<td width="50%" valign="top">

### Finished work in the chat

Ask in plain words. Get back a plan, a report or a chart, with bigger jobs on a task list.

<img src="docs/images/chat.png" alt="A bot planning a week of posts as a page, with its task list beside it" width="100%">

</td>
<td width="50%" valign="top">

### Its own computer

A browser and files of its own. Watch it work, or take over when it gets stuck.

<img src="docs/images/browser.png" alt="A bot's computer, opened full size, searching a map for cafés" width="100%">

</td>
</tr>
<tr>
<td width="50%" valign="top">

### Asks before it acts

Allow or Deny on anything that matters. Logins go into a vault the bot can use but never read.

<img src="docs/images/approvals.png" alt="Gmail allowed, then a secure form asking for a login" width="100%">

</td>
<td width="50%" valign="top">

### Works while you talk

Long jobs run beside the chat. Pick up the result when it's ready.

<img src="docs/images/tasks.png" alt="A coding task running in a thread, ready for review" width="100%">

</td>
</tr>
</table>

## Get started

### On your PC

1. **Download miko:** [Windows](https://github.com/irfnmzk/miko/releases/latest/download/miko-setup-windows-amd64.exe), or for Linux see the table below, then open it.
2. **Sign in to your AI.** Pick Claude Code, Codex, Antigravity or Kiro and sign in with your subscription, or paste an API key.
3. **Say hi to your first bot.** Give it a name and a job, and tell it what you need.

<details>
<summary><b>Install steps for each system</b></summary>

<br>

The desktop app runs miko in a window, only while it's open.

| System | Download | Install |
|---|---|---|
| Windows 10 or 11 | [`miko-setup-windows-amd64.exe`](https://github.com/irfnmzk/miko/releases/latest/download/miko-setup-windows-amd64.exe) | Open it. Windows may show "Windows protected your PC" the first time, because the app isn't signed yet: choose More info, then Run anyway |
| Debian 12+, Ubuntu 24.04+, Linux Mint 22+ | `miko-desktop_<version>_amd64.deb` from the [latest release](https://github.com/irfnmzk/miko/releases/latest) | `sudo apt install ./miko-desktop_*_amd64.deb` |
| Fedora | `miko-desktop-<version>.x86_64.rpm` from the [latest release](https://github.com/irfnmzk/miko/releases/latest) | `sudo dnf install ./miko-desktop-*.x86_64.rpm` |
| openSUSE Tumbleweed | `miko-desktop-<version>.x86_64.rpm` from the [latest release](https://github.com/irfnmzk/miko/releases/latest) | `sudo zypper install ./miko-desktop-*.x86_64.rpm` |
| Other Linux | [`miko-desktop-linux-amd64.tar.gz`](https://github.com/irfnmzk/miko/releases/latest/download/miko-desktop-linux-amd64.tar.gz) | Unpack it and run `miko-desktop`. It needs GTK 4 and WebKitGTK 6.0 |

**Updating:** on Windows and with the tar.gz, the app opens an Update / Not now dialog when a new version is out, even when it is connected to another workspace. You can also update from Settings → About. The `.deb` and `.rpm` add miko's package repository, so new versions arrive with your system's updates. Uninstall on Windows from Settings → Apps.

miko only listens on your own computer. Nobody else on your network can reach it unless you set that up.

</details>

### On your phone

The miko app for Android opens your desktop's bots and any miko server, with chats, approvals, tasks and your bots' screens.

> [!NOTE]
> The Android app is in alpha: expect rough edges and missing screens, and report problems in [issues](https://github.com/irfnmzk/miko/issues).

1. **Install the app:** download [`miko-android.apk`](https://github.com/irfnmzk/miko/releases/latest/download/miko-android.apk) on the phone and open it. Android asks once to allow installing apps from your browser.
2. **Connect it to your desktop:** in miko on the PC, open Settings → Devices, pick Home network (same Wi-Fi) or Tailscale (from anywhere), turn on Phone access and choose Pair a phone. In the app, tap Add workspace → Scan QR code.
3. **Or to a server:** in the server's miko, open Settings → Devices and add a device, then scan its QR code in the app. The app connects over HTTPS, or over plain HTTP on your home network.

<details>
<summary><b>More about the app</b></summary>

<br>

- **Several workspaces:** pair your desktop and your servers; the app lists all their bots together.
- **Updating:** download the new `miko-android.apk` from the [latest release](https://github.com/irfnmzk/miko/releases/latest) and open it; it installs over the old one and keeps your workspaces.
- **Privacy:** the app talks only to the workspaces you pair, directly, with no relay. Only the app can sign in through the desktop's Phone access, not a browser.
- **iPhone:** not yet.

</details>

### On a server

Run miko on an always-on machine so bots keep working while your laptop is closed, and open it from any browser, including your phone.

<details>
<summary><b>With Docker</b></summary>

<br>

Copy [`deploy/compose.yaml`](deploy/compose.yaml) to your server, set `MIKO_URL` to the address you'll open it at, then:

```sh
docker compose up -d
docker compose logs miko
```

The log has your sign-in link. To update, run `docker compose pull`, then `docker compose up -d`.

</details>

<details>
<summary><b>Without Docker, on Linux</b></summary>

<br>

This installs miko into `~/.local/bin` as a systemd user service. Run it again to update.

```sh
curl -fsSL https://raw.githubusercontent.com/irfnmzk/miko/main/deploy/install.sh | bash
~/.local/bin/miko pair                # prints your sign-in link
loginctl enable-linger $USER          # keep it running after you log out
```

With the install script, a server that has Docker or Podman also runs your bots' computers; you can add more machines over SSH from Settings → Computers.

</details>

Either way, miko listens on `127.0.0.1:7420`. Put it behind a reverse proxy with HTTPS, or use [`tailscale serve`](https://tailscale.com/kb/1312/serve). On a server where you can't sign in to an agent's command line tool, add its API key in Settings → Harnesses instead.

### As a developer

Want to build on miko or send a fix? Jump to [For developers](#for-developers).

## FAQ

<details>
<summary><b>Is it free?</b></summary>

<br>

Yes. miko is free and open source under the MIT license. You only pay for the AI you already use: your existing subscription, or the API key you add, where miko shows what each bot spends.

</details>

<details>
<summary><b>Where's my data?</b></summary>

<br>

On your own computer or your own server. Chats, files, tasks and the password vault stay in your miko, not in someone else's cloud. The only thing that leaves is what your bots send to the AI you chose.

</details>

<details>
<summary><b>Which AI do I need?</b></summary>

<br>

miko doesn't sell AI. Your bots think with an account you already have:

| You have | How miko uses it |
|---|---|
| A subscription to Claude Code, Codex, Antigravity or Kiro | Install its command line tool and sign in once. miko drives it, and your subscription pays for the bots' work. More are on the way ([#55](https://github.com/irfnmzk/miko/issues/55)) |
| An API key from OpenRouter, OpenAI, Google, DeepSeek, Mistral or any OpenAI-compatible service | Add it in Settings → Harnesses. miko runs the bot itself and shows what each bot spends. Local models through Ollama or LM Studio work too |

A subscription always goes through that company's own tool, so miko never holds your sign-in.

</details>

<details>
<summary><b>Does it work on my phone?</b></summary>

<br>

Yes. miko works in any browser, including on your phone, and can send you a notification when a bot needs you. Over HTTPS you can add it to your home screen and it opens like an app. To reach it away from home, run it on a server or use something like Tailscale.

<p align="center">
  <img src="docs/images/phone.png" alt="miko on a phone: the list of bots and a chat asking for a login" width="480">
</p>

</details>

<details>
<summary><b>Can my team use it?</b></summary>

<br>

Yes. Invite the people you work with. Each person gets their own bots, and you decide how much computer power and storage each can use. Share a bot with some or all of your team, and everyone talks to it in the same chat with the same task list.

</details>

## How it works

<details>
<summary><b>The short version for the curious</b></summary>

<br>

![You talk to miko; miko asks the AI what to do, runs each step on the bot's computer and connects to your apps](docs/images/how-it-works.png)

You only ever talk to miko. miko asks the AI what to do next, then carries out each step itself on the bot's computer, so the AI never touches your machines directly. That's why miko can stop and ask you first, and why the vault can give a bot a login without showing it the password.

miko is one program that holds your workspace: bots, chats, tasks and the vault, in one SQLite file. The web app is built into it, so there's nothing else to run.

Each bot's computer is a small container with its own share of CPU and memory, on the miko machine or on other machines you add. A bot's files are backed up to miko regularly, so if a computer is deleted or a machine dies, the bot picks up its work on another one. In the desktop app, bots can use your own PC instead, and anything risky waits for your approval.

</details>

## For developers

miko is written in Go with a React web app built into the same binary. [`AGENTS.md`](AGENTS.md) explains how to work on it, [`docs/architecture.md`](docs/architecture.md) describes how each part works, and [`docs/decisions.md`](docs/decisions.md) lists the choices made along the way and why.

```sh
make dev    # a development copy at http://127.0.0.1:7420
make check  # format, lint and type checks
make test   # Go and web tests
```

miko stays small on purpose, so read [`CONTRIBUTING.md`](CONTRIBUTING.md) before you open a pull request. Questions, bugs and ideas go in [issues](https://github.com/irfnmzk/miko/issues).

## License

[MIT](LICENSE)
