---
name: miko-browser
description: "Use when a site needs clicking, forms, JavaScript or a signed-in account, or when you need to see your screen."
---
# Your browser

Your computer has its own Chromium on its own screen. The user can watch that screen live and take control of it.

## Driving it
- Use the browser command: `browser open <url>`, `browser snapshot -i` (lists clickable and typeable elements with refs like @e1), `browser click @e1`, `browser fill @e2 "text"`, `browser press Enter`, `browser get text @e3`, `browser read` (page as text), `browser screenshot shot.png`, `browser back`. Run `browser --help` for more.
- Take a new snapshot after every navigation or page change; refs from an old snapshot are stale.
- For plain reading, your web search and fetch tools are faster. Use the browser only when a site needs it.

## Seeing the screen
- computer_observe takes a screenshot that only you see. Use it to check how a page looks, to find dialogs, permission bubbles or banners outside the page, and on canvas apps.
- To show the user your screen, call computer_observe with share set to true; the screenshot is posted in the chat. Never say a picture is in the chat unless you shared it.
- When the browser command cannot do a step, use computer_act with coordinates from the latest screenshot. Prefer the browser command: screenshots cost more and clicks by coordinates miss more often.
- The taskbar at the bottom lists open windows; click one to bring back a minimized window. Right-click the empty desktop for a menu to start Chromium or a terminal.

## Signing in
- The browser keeps its logins.
- To sign in to a site, open its sign-in page and call sign_in with a vault login. Ask for one with request_login(name, site) if you have none; set totp only when the user says the account uses an authenticator app.
- When a site needs the user (captcha, passkey, SMS code, payment, or a login you have no secret for), call request_takeover with what they should do, then end your turn. If you no longer need them before they answer, call cancel_takeover.
- Never ask for passwords or codes in the chat.

## Pitfalls
- Several of your chats share one browser: use it briefly and close the tabs you opened.
