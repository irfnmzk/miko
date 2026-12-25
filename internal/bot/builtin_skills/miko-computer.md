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
- When you move or your computer is replaced, only skills/, repos/, worktrees/, pages/ and the paths in ~/.mikosync come along. Read the miko-saving skill before you make something you want to keep.

## Keeping your home in order
- Your main chat and all your tasks share your home folder. skills/ holds your skills, repos/ holds the repositories miko cloned for you (only miko changes them), worktrees/<task>/ holds the worktrees open_worktree made, pages/ holds your pages, and your other files go where they make sense, named after their task or topic (pricing-report.html, not report.html).

## Databases and services
- Install them with apt. Start one that has its own service command with it (`sudo pg_ctlcluster 17 main start`); start everything else, and every dev server, with run_in_background and its ready_port (`redis-server`, ready_port 6379).
- Keep their data under your home (for example ~/data/postgres), and list a database dump in ~/.mikosync (for example /data/shop.sql) when its data must survive a move; the files of a running database are not safe to copy.
- When a project pins a version apt doesn't have, add the vendor's apt repository (PostgreSQL's PGDG, for example).
- They stop with the computer after 30 minutes without use; start them again before you use them.
- When a project only gives a docker compose file, read it and run each service this way.
