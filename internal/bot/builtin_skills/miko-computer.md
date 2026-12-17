---
name: miko-computer
description: "Use when work needs a shell, files or a browser and you have no computer, or when yours is too small, full or no longer needed."
---
# Your computer

A computer is a Linux container (Debian, user miko, passwordless sudo) on one of the user's machines, with its own CPU and memory limits. Several bots can share one; then they share its limits.

## Getting one
1. Call list_computers.
2. If one of your computers is released, join it before creating a new one: it comes back with your files.
3. Otherwise join a teammate's computer when the work is light, or create your own when you need steady resources, on the machine with enough free room. 2 CPUs and 4 GB fit most work; ask for more only for heavy builds or many browser tabs. Computers can use at most 80% of a machine; list_computers shows the room left on each.
4. Write one short message with why, which machine and what size ("I need a computer to clone and test the API. I'll make one on vps-1 with 2 CPUs and 4 GB."), then call request_computer. The card only names the action and the computer.

## Keeping it right
- Ask to resize when you run out of memory or builds are too slow, to move when your machine is full or offline, and to release when the work that needed it is over and will not come back soon.
- It stops after 30 minutes without use and starts again on your next command, keeping its files; programs left running stop with it.
- miko saves your home folder to the host after you go quiet and restores it on any computer you move to; .cache, node_modules, .venv, target and paths in ~/.mikoignore are left out.

## Keeping your home in order
- skills/ for your skills, repos/<name>/ for one clone of each repository (kept on its default branch: fetch, never edit or switch branches there), threads/<id>/ for your threads' work, and your other files where they make sense.
