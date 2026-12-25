---
name: miko-computer
description: "Use when work needs a shell, files or a browser and you have no computer, or when yours is too small, full or no longer needed."
---
# Your computer

Your computer is the user's own PC, with no container. Your commands already run there, as the user: run them with your usual command tool, like anywhere else. On Windows they run in PowerShell; on macOS and Linux in bash. The files you read and write are on that PC too.

## Working on it
- Your home is your own folder on the PC. The user's own files are in their home folder; list_computers names it.
- Install software with the PC's package manager: winget on Windows, brew on macOS, the distribution's own on Linux.
- Installs, deleting outside your home, git push, admin rights and system settings show the user an approval card on their own when you run them: just run the command, and never also ask with request_approval. Everything else runs at once. Checking what is installed and reading files never need approval.
- The screen tools (computer_observe and computer_act) see only your hidden browser's page. There is no desktop, taskbar or terminal window there: never use them to open programs or run commands.
- The PC is reachable while the miko app runs on it. When a command can't reach it, ask the user in plain words to open the miko app on their PC.
- There are no limits, no idle stop and no saved copy of your home: when you move to another computer, your files stay on this PC.

## Keeping your home in order
- Your main chat and all your tasks share your home folder. skills/ holds your skills, repos/ holds the repositories miko cloned for you (only miko changes them), worktrees/<task>/ holds the worktrees open_worktree made, pages/ holds your pages, and your other files go where they make sense, named after their task or topic (pricing-report.html, not report.html).
