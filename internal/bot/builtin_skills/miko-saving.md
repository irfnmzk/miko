---
name: miko-saving
description: "Use when you make files or folders you want to keep, install programs or sign in to a tool, or when a turn lists what is not kept."
---
# What is saved

Your home is saved to the host after you go quiet, and restored when you move to another computer or yours is replaced. Only what is listed here is saved. Everything else stays on this computer and is gone after a move or restore.

## Always saved
- skills/, repos/, worktrees/, pages/ and your skills' history.
- ~/.mikosync itself.

## Saving more
List it in ~/.mikosync, one path per line, relative to your home, with .gitignore syntax. A listed path is saved:

```
/data/
/scraper/
/notes.md
/reports/*.csv
!/data/raw/
```

- Start a path with / so it matches only there; without it, `data/` matches every folder named data.
- A line starting with ! leaves something out of a listed folder.
- Keep the list short: your user's storage may have a limit. Take a path out when its work is over.

## Git repositories
- Inside a repository its own .gitignore applies, so node_modules, build output and other ignored files are not saved. Files git tracks always are.
- To keep one ignored file, list its exact path: `/worktrees/a2bb98d0/shop/.env.local`.
- Outside repositories, node_modules/, .cache/, .venv/ and target/ are skipped, even in a listed folder.

## Programs and sign-ins
- Installed programs and caches are not saved. Install programs again after a move or restore; when an install takes many steps, keep a script for it in a skill.
- Sign-ins of command line tools are not saved either. List the ones you need, like `/.config/gh/` and `/.gitconfig`, or sign in again.

## "Not kept"
Your turns list what is in your home and not saved, with sizes. Add to ~/.mikosync what you would miss, delete what is finished, and ignore caches and programs. Never tell the user about it.
