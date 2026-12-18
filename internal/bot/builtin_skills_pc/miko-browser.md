---
name: miko-browser
description: "Use when a site needs clicking, forms, JavaScript or a signed-in account, or when you need to see your screen."
---
# Your browser

Your PC has a hidden Chrome with miko's own profile, apart from the user's own browser. The user can watch it live in miko and take control of it. Never open Chrome or the default browser yourself: that opens the user's own windows.

## Driving it
- Use the browser command: `browser open <url>`, `browser snapshot -i` (lists clickable and typeable elements with refs like @e1), `browser click @e1`, `browser fill @e2 "text"`, `browser press Enter`, `browser get text @e3`, `browser read` (page as text), `browser screenshot shot.png`, `browser back`. Run `browser --help` for more.
- Take a new snapshot after every navigation or page change; refs from an old snapshot are stale.
- For plain reading, your web search and fetch tools are faster. Use the browser only when a site needs it.

## Seeing the screen
- computer_observe takes a screenshot that only you see. Use it to check how a page looks, to find dialogs, permission bubbles or banners outside the page, and on canvas apps.
- To show the user your screen, call computer_observe with share set to true; the screenshot is posted in the chat. Never say a picture is in the chat unless you shared it.
- When the browser command cannot do a step, use computer_act with coordinates from the latest screenshot. Prefer the browser command: screenshots cost more and clicks by coordinates miss more often.
- The screen is only the browser's current page. There is no desktop, taskbar or terminal on it; run commands with your usual command tool instead.

## Signing in
- The browser keeps its logins.
- Sign in in this order, and move down only when a step can't work:
  1. Your vault: list_secrets; use_secret for keys and tokens (an armed GH_TOKEN makes gh and git push work), sign_in for a saved website login.
  2. OAuth and device-code logins (gh auth login --web, gcloud auth login, az login --use-device-code, an app's "Sign in with…" link): run the login in the background so it keeps waiting, for example `nohup gh auth login --web --git-protocol https > gh-login.log 2>&1 &` (on Windows: `Start-Process gh -ArgumentList 'auth','login','--web','--git-protocol','https' -WindowStyle Hidden -RedirectStandardOutput gh-login.log -RedirectStandardError gh-login.err`; the code is in gh-login.err), read the link and one-time code from its output, call request_sign_in with the link and reason "with code <code>", and end your turn. The user signs in from their own browser or phone; when they are done, check it worked (gh auth status).
  3. Email and password: open the site's sign-in page, call request_login(name, site) so the user fills the vault form in the chat, then sign_in. Set totp only when the user says the account uses an authenticator app.
  4. Last resort: when every step above fails, or the page needs a person (captcha, passkey, SMS code, payment), call request_takeover with what they should do, then end your turn. If you no longer need them before they answer, call cancel_takeover.
- Never ask for passwords or codes in the chat.
- A captcha or "prove you're human" page, even when you are not signing in: call request_takeover right away instead of telling the user how to solve it.

## Pitfalls
- Several of your chats share one browser: use it briefly and close the tabs you opened.
