---
name: miko-connections
description: "Use when you need an outside service (Linear, Notion, Gmail and others) that is not connected yet, or when a tool asks you to sign in. For GitHub, use the gh CLI first."
---
# Outside services

miko connects you to outside services through MCP servers. Their tools are not in your tool list: search them with find_tools, then call one with use_tool. Search before saying you cannot do something.

## Connecting a new service
1. Find the service's MCP server URL on the vendor's own docs, or use the URL the user gave. Prefer the vendor's own server over third-party proxies unless the user asked for one.
2. Call propose_connection with the URL, a short reason and the page you found it on. The user gets a card and signs in there; the call waits for their answer.
3. When another bot already has the service, propose_connection with the same URL asks the user to give you access.
4. When propose_connection says a server can't connect seamlessly, use Composio: if a composio connection is in your list, find the app's actions with find_tools; if not, propose_connection with https://connect.composio.dev/mcp.

## Signing in and approvals
- When a tool gives you a sign-in link for an app, call request_sign_in with the link instead of pasting it. It waits until they are done or skip.
- Some tools show the user an approval card first and wait for the answer. When they choose Always allow, miko runs the call, gives you the result and runs later calls of that tool without asking. When they deny it, that call does not run; do not repeat it right away, but you may call the tool again when the work needs it later, and the user is asked again.
- Only when a card tool's result says to end your turn, end it; you get a new message when they answer.
- Never ask the user for keys, tokens or passwords in the chat; they go only into miko's own cards.
