# Contributing to miko

Thanks for wanting to help. Please read this first: it will save us both time.

## Simple on purpose

miko does a few things and tries to do them well. It stays small on purpose. Every feature is code someone has to understand, test and keep working, and a tool that grows every week ends up full of things most people never use.

So most of the time, the answer to a new feature is no. That isn't about you or your idea. It's how miko stays simple.

## What we welcome

- **Bug fixes.** Something that is broken, crashes, got worse in a new release, or is clearly too slow.
- **Bug reports.** A clear [issue](https://github.com/irfnmzk/miko/issues) with the steps to reproduce it, what you expected and what you saw, and your miko version and system.
- **Testing a release** on your Linux distro or Windows version, and saying what broke.
- **Fixes to the docs** where they are wrong or out of date.

## What we don't take

Pull requests for these get closed, even when the code is good:

- New features, settings or options nobody asked for
- UI redesigns
- Refactors and cleanups that don't fix a bug
- New dependencies

Have an idea anyway? Open an issue and explain the problem it solves for you. If it fits, the maintainer may build it or ask you to. Only then open a pull request, and link the issue.

## Before you start

Search the open [issues](https://github.com/irfnmzk/miko/issues) and [pull requests](https://github.com/irfnmzk/miko/pulls) first. If one already covers your bug, test it and comment with what you saw. That helps more than a second pull request.

A small fix for an obvious bug needs no issue. For anything larger, open an issue first so we can agree on the fix before you write it.

## Setup

You need Go (the version in [`go.mod`](go.mod)), Node with pnpm for the web app, and Docker or Podman if your change touches the bots' computers.

```sh
make dev        # a development copy at http://127.0.0.1:7420
make check      # format, lint and type checks
make test       # Go and web tests
make test-race  # Go tests with the race detector
```

[`AGENTS.md`](AGENTS.md) has the full rules for working in this repository: layout, code style and the mistakes that break a running miko. [`docs/architecture.md`](docs/architecture.md) explains how each part works.

## Rules for a pull request

1. **One problem per pull request.** Include everything that fix needs (code, tests, docs) and nothing else.
2. **Checks pass.** `make check` and `make test` pass, and `make test-race` too when you changed Go code.
3. **Show that it works.** Say how you found the bug, how you checked the fix and what you saw. UI changes need before and after screenshots, uploaded to the pull request, not committed.
4. **Title is the commit.** Pull requests are squash merged, so the title is `type: short subject`, 50 characters at most, lowercase start, no period. Types: `fix`, `perf`, `docs`, `test`, `chore`.
5. **Plain commits.** No AI watermarks: no `Co-Authored-By` lines for tools, no "Generated with".

Using an AI coding agent is fine. Point it at [`AGENTS.md`](AGENTS.md), and read what it wrote before you open the pull request: you own what you submit.

The maintainer may fix the same bug in a fresh pull request instead of going back and forth on yours. When that happens, you get credit and a link back to your work.

## Security

Found a security problem? Don't open a public issue. Report it privately through [GitHub's security advisories](https://github.com/irfnmzk/miko/security/advisories/new).

## License

By contributing, you agree that your work is released under the [MIT license](LICENSE).
