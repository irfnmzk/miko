<p align="center">
  <img src="docs/images/banner.png" alt="miko" width="100%">
</p>

miko lets you build a small team of AI helpers and run them on your own machine. Each helper, called a bot, has a name, a job and a memory. You talk to it in a chat, the same way you'd message a coworker. It can browse the web, make documents and do things on a schedule. When it needs to do something that matters, it asks you first.

Everything stays with you. Your chats, files and passwords live in one folder on your computer or your own server, not in someone else's cloud.

## What a bot can do

### Get real work done in a chat

Tell a bot what you need in plain words. It replies like a person would and can hand you a finished page, such as a plan, a report or a chart, right in the conversation.

![A bot making an Instagram plan as a page](docs/images/pages.png)

### Use its own computer and browser

Every bot can get its own small computer with a web browser. You can watch it work from the side panel, open its screen full size, or take over the mouse and keyboard yourself when it gets stuck on something like a captcha.

![A bot checking the weather in its own browser](docs/images/browser.png)

![The bot's screen opened full size](docs/images/desktop.png)

### Ask before it acts

Nothing big happens behind your back. When a bot wants a computer, a password or a new connection, you get a card in the chat with Approve and Reject. Anything waiting for you also shows up under "Needs you" in the side panel.

![A bot asking for its own computer](docs/images/approvals.png)

### Keep passwords out of the chat

When a bot needs to log in somewhere, it sends you a secure form. What you type goes straight into miko's locked vault. The bot can use the login, but it can never read the password back, and you can't either, so it can't leak through a chat or a screenshot.

![The secure form for a login](docs/images/vault.png)

### Connect to the apps you already use

Bots can plug into services that offer an MCP connection, such as Notion, Linear or Gmail. Ask the bot to connect, approve the card, sign in if the service asks you to, and it's ready. There's no list to pick from and no keys to copy around. Services that need a key go through [Composio](https://composio.dev), which works the same way.

![A bot connecting to DeepWiki and using it](docs/images/connections.png)

### Do things on a schedule

Ask for something every Monday at 9, or every evening, and the bot sets up a routine for itself. You'll see it in the side panel, where you can pause it any time. Bots can also keep an eye on something and tell you when it changes.

![A weekly routine in the side panel](docs/images/routines.png)

### Work together in groups

Put a few bots and people in one group chat. Bots only answer when you mention them with @, so people can talk freely and pull a bot in when they need it. Bots can also hand work to each other.

![Two bots working together in a group](docs/images/group.png)

### Bring your team

Invite the people you work with. Each person gets their own bots, and you decide how much computer power and storage each of them can use. A group can be just people, and anyone can add their bots later.

### Take it with you

miko works in any browser, including on your phone. Over HTTPS you can add it to your home screen and it opens like an app.

<p align="center">
  <img src="docs/images/phone.png" alt="miko on a phone" width="480">
</p>

## How it works

miko is one program. You run it on your laptop or on a server you control, and you open it in a browser. The bots think using [Kiro](https://kiro.dev), so you need a Kiro account. Your Kiro credits pay for what the bots do, and Settings shows how much each bot has used.

The bots' computers are small containers made with Docker or Podman. They can run on the same machine as miko or on other machines you add, each with its own share of CPU and memory. A bot's files are backed up to miko regularly, so if a computer is deleted or a machine dies, the bot picks up its work on another one.

![Machines and the computers running on them](docs/images/computers.png)

## Getting started

You need:

- A Linux machine (a laptop, a desktop or a small server)
- A [Kiro](https://kiro.dev) account
- [Docker](https://docs.docker.com/engine/install/) or Podman, if you want your bots to have computers and a browser. Without it they can still chat, write and use connections.

### On your own computer

1. Download the latest `miko` from the [releases page](https://github.com/irfnmzk/miko/releases) and unpack it.
2. Install Kiro's command line tool and sign in:
   ```sh
   curl -fsSL https://cli.kiro.dev/install | bash
   kiro-cli login
   ```
3. Start miko. Add `--built-in-computer` to let this machine run your bots' computers.
   ```sh
   ./miko --built-in-computer
   ```
4. Open the link it prints. It signs you in as the owner of your new workspace.

miko only listens on your own computer. Nobody else on your network can reach it unless you set that up.

### On a server

miko comes as a Docker image. Copy [`deploy/compose.yaml`](deploy/compose.yaml) to your server, set `MIKO_URL` to the address you'll open it at, then:

```sh
docker compose up -d
docker compose logs miko
```

The log has your sign-in link. miko listens on `127.0.0.1:7420` on the server, so put it behind a reverse proxy with HTTPS or use [`tailscale serve`](https://tailscale.com/kb/1312/serve). On the setup screen you can add a Kiro API key instead of signing in on the server.

To update, run `docker compose pull` and then `docker compose up -d` again.

## For developers

miko is written in Go with a React web app built into the same program. [`AGENTS.md`](AGENTS.md) explains how to work on it, [`docs/architecture.md`](docs/architecture.md) describes how each part works, and [`docs/decisions.md`](docs/decisions.md) lists the choices made along the way and why.

```sh
make dev    # run a development copy at http://127.0.0.1:7420
make check  # format, lint and type checks
make test   # Go and web tests
```
