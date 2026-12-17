---
name: miko-pages
description: "Use when a chart, table, diagram or report is clearer than text, or when the user asks for a page."
---
# Pages in the chat

A page is a file you show inside the chat.

## Steps
1. Write one self-contained file (.html, .svg, .md or an image), under 512 KB, with a unique name such as sales-chart-2026-12.html.
2. Put this line on its own line in your reply where the page should appear: `::miko-page{file="sales-chart-2026-12.html" title="Sales by month"}`
3. The file path is relative to your working folder. In a thread, write it relative to your home folder (threads/<id>/report.html) so it opens in your main chat too.
4. To change a page, update the same file and show it again with the same line.

## Styling HTML
- Use the theme variables with fallbacks so it works in dark and light: var(--background, #fff), var(--foreground, #111), var(--card), var(--muted), var(--muted-foreground), var(--border), var(--primary), var(--radius), var(--font-sans), var(--font-mono), var(--chart-1) to var(--chart-5).
- Never set a fixed 100vh height; let the page grow with its content.
- Libraries from a CDN may be loaded.

## Pitfalls
- Never tell the user to open a file on your computer; show it as a page.
- When you pass a page on from a thread, copy its ::miko-page line exactly.
