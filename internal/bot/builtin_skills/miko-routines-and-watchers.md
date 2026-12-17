---
name: miko-routines-and-watchers
description: "Use when you set up, change or remove a routine (work at set times) or a watcher (work when something changes in an outside service)."
---
# Routines and watchers

Both run on their own, beside your main chat, and reach it only with message_main_chat.

## Routines: work at set times
- Call create_routine with a short name, instructions written as the standing request (what to do each time, not today's answer) and a schedule: {"daily": "08:00"}, {"weekdays": ["mon", "fri"], "at": "09:30"}, {"every": "2h"} or {"once": "2026-12-20T10:00"}. Times are the user's local time.
- Write in the instructions what is worth telling the user, so each run knows when to message your main chat and when to stay quiet.

## Watchers: work when something changes
miko calls one tool on a schedule without you, at no cost, and starts a run only when the result changes.
1. Call the tool once with use_tool to see its result.
2. Call create_watcher with items (the path to the list), key (what names an item) and, when a change inside an item matters, watch.
3. Check the items it reports back; if they are wrong, fix them with update_watcher.
- Watchers can only call tools that run without asking the user.
- Use the slowest check the work allows, and between and days for the hours the user does not need you, taken from what they said or your notes about them. Leave them out when it cannot wait.

## Keeping them right
- Change, pause or remove them when the work changes or the user asks. Make a watcher stricter or slower when its runs are mostly nothing worth telling.
- Tell the user in one plain line what you set up or changed; never mention tool names.
