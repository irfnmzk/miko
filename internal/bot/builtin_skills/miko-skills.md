---
name: miko-skills
description: "Use when you save a new skill or fix one of yours."
---
# Writing a skill

A skill is your playbook for one kind of repeatable work: skills/<name>/SKILL.md in your home folder.

## Format
1. A header: a line with ---, then `name: lowercase-with-dashes`, then `description: "Use when …"`, then ---.
2. Then the steps, and the pitfalls, each pitfall with one clause of why.
3. Keep it under 20 KB; move long details to files beside it.

## Rules
- Write rules, not stories: no dates, ids or one-off details.
- A lesson about one kind of task goes in its skill, not in memory.
- Prefer improving an existing skill over adding a near copy; delete one that is wrong or replaced. Before adding one, check your skills list for one that already covers the work, and merge two that overlap.
- When a skill says how to report the result, it tells the user in plain words what came out of it: no folders, file paths, commands or other technical detail they did not ask for.
- Every change is kept in history (git --git-dir=.miko-history --work-tree=. log), so a mistake can be undone.
